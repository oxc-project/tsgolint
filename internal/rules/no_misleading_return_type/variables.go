package no_misleading_return_type

import (
	"github.com/microsoft/TypeScript/tsc/shim/ast"
	"github.com/microsoft/TypeScript/tsc/shim/checker"
	"github.com/typescript-eslint/tsgolint/internal/collections"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

// Subclasses and writes to captured variables can appear after the function.
func (c *analysis) indexFile() {
	if c.writes != nil {
		return
	}
	c.writes = make(map[*ast.Symbol]*ast.Node)
	c.sources = make(map[*ast.Node][]*ast.Node)
	var signatures []*ast.Node
	var visit func(*ast.Node) bool
	visit = func(node *ast.Node) bool {
		switch node.Kind {
		case ast.KindIdentifier, ast.KindAsExpression, ast.KindTypeAssertionExpression, ast.KindSatisfiesExpression,
			ast.KindPropertyAccessExpression, ast.KindElementAccessExpression:
			if write := ast.GetAssignmentTarget(node); write != nil {
				c.recordWrite(node, write)
			} else if ast.IsElementAccessExpression(node) {
				c.elements = append(c.elements, node)
			}
		case ast.KindDeleteExpression:
			c.recordWrite(node.Expression(), node)
		case ast.KindCallExpression, ast.KindNewExpression:
			c.calls = append(c.calls, node)
		case ast.KindMethodDeclaration, ast.KindConstructor:
			if node.Body() == nil && ast.IsClassLike(node.Parent) && !ast.HasAbstractModifier(node) {
				signatures = append(signatures, node)
			}
		case ast.KindHeritageClause:
			for _, base := range node.AsHeritageClause().Types.Nodes {
				name := ast.SkipParentheses(ast.GetHeritageClauseElementName(base))
				if !ast.IsIdentifier(name) {
					continue
				}
				if symbol := c.ctx.TypeChecker.GetSymbolAtLocation(name); symbol != nil {
					c.baseClasses.Add(symbol)
				}
			}
		}
		return node.ForEachChild(visit)
	}
	c.ctx.SourceFile.ForEachChild(visit)
	// A later assignment can invalidate a computed overload key.
	for _, signature := range signatures {
		c.overloads.Add(c.overloadKey(signature))
	}
}

// A field initializer has its own scope. Its computed name and type use the enclosing scope.
func variableScope(node *ast.Node) *ast.Node {
	for {
		scope := ast.GetThisContainer(node, true, false)
		if ast.IsFunctionLikeDeclaration(scope) || ast.IsClassStaticBlockDeclaration(scope) ||
			ast.IsModuleDeclaration(scope) || ast.IsSourceFile(scope) ||
			(ast.IsInitializedProperty(scope) && ast.IsNodeDescendantOf(node, scope.Initializer())) {
			return scope
		}
		node = scope
	}
}

func unwrap(node *ast.Node) *ast.Node {
	return ast.SkipOuterExpressions(node, ast.OEKAll)
}

func (c *analysis) currentValue(expr *ast.Node) *ast.Node {
	expr = c.initializer(expr)
	if ast.IsAccessExpression(expr) {
		if key := ast.GetElementOrPropertyAccessName(expr); key != nil {
			return c.assignedValue(expr.Expression(), key)
		}
	}
	return expr
}

func (c *analysis) localBinding(id *ast.Node) *ast.Symbol {
	if !ast.IsIdentifier(id) {
		return nil
	}
	s := utils.GetVariableSymbol(c.ctx.TypeChecker, id)
	if s != nil {
		if d := s.ValueDeclaration(); d != nil && ast.IsDeclarationBindingElement(d) && ast.GetSourceFileOfNode(d) == c.ctx.SourceFile {
			return s
		}
	}
	return nil
}

func (c *analysis) initializer(expr *ast.Node) *ast.Node {
	var seen collections.Set[*ast.Symbol]
	expr = unwrap(expr)
	for ast.IsIdentifier(expr) {
		s := c.localBinding(expr)
		if _, written := c.writes[s]; s == nil || written || !seen.AddIfAbsent(s) {
			break
		}
		decl := s.ValueDeclaration()
		if args := c.arguments.Get(decl); ast.IsParameterDeclaration(decl) && len(args) == 1 && args[0] != nil && decl.Initializer() == nil {
			expr = unwrap(args[0])
		} else if v := utils.GetVariableDeclaration(s, c.ctx.SourceFile); v != nil {
			expr = unwrap(v.Initializer())
		} else if utils.IsRestParameterDeclaration(decl) {
			return decl
		} else {
			break
		}
	}
	return expr
}

func isDeclarationFlow(flow *ast.FlowNode) bool {
	return flow.Flags&ast.FlowFlagsAssignment != 0 && flow.Node != nil && ast.IsVariableDeclaration(flow.Node)
}

// Follow the current assignment only within a straight-line flow.
func reachingAssignment(use, decl, write *ast.Node) *ast.Node {
	for f := use.FlowNodeData().FlowNode; f != nil; f = f.Antecedent {
		if f.Flags&ast.FlowFlagsAssignment != 0 {
			if f.Node == decl || f.Node == write || write == nil && !isDeclarationFlow(f) {
				return f.Node
			}
		} else if f.Flags&ast.FlowFlagsCall == 0 {
			break
		}
	}
	return nil
}

func (c *analysis) returnedValue(ref *ast.Node) *ast.Node {
	for ast.IsIdentifier(ref) {
		decl := utils.GetVariableDeclaration(c.localBinding(ref), c.ctx.SourceFile)
		if decl == nil || reachingAssignment(ref, decl, nil) != decl {
			break
		}
		init := ast.SkipParentheses(decl.Initializer())
		if !ast.IsIdentifier(init) && !ast.IsAccessExpression(init) {
			break
		}
		ref = init
	}
	return ref
}

// Calls can invalidate a narrowed property without reassigning its owner.
func (c *analysis) propertyAfterCalls(ref *ast.Node, narrowed *checker.Type) *checker.Type {
	if !ast.IsAccessExpression(ref) {
		return nil
	}
	name := ast.GetElementOrPropertyAccessName(ref)
	if name == nil {
		return nil
	}
	tc := c.ctx.TypeChecker
	for flow := ref.FlowNodeData().FlowNode; flow != nil; flow = flow.Antecedent {
		if isDeclarationFlow(flow) {
			continue
		}
		if flow.Flags&ast.FlowFlagsCall == 0 {
			break
		}
		declared := tc.GetTypeOfPropertyOfType(tc.GetTypeAtLocation(ref.Expression()), name.Text())
		if declared == nil || tc.IsTypeAssignableTo(declared, narrowed) {
			break
		}
		if sig := tc.GetResolvedSignature(flow.Node); sig != nil && !c.mayChangeProperty(sig.Declaration(), ref, narrowed) {
			continue
		}
		return declared
	}
	return nil
}

func (c *analysis) mayChangeProperty(fn, ref *ast.Node, narrowed *checker.Type) bool {
	if c.isReadOnlyCall(fn) {
		return false
	}
	if !ast.IsFunctionLikeDeclaration(fn) || fn.Body() == nil {
		return true
	}
	body := singleExpression(fn.Body())
	if body == nil || !ast.IsAssignmentExpression(body, true) || !ast.IsAccessExpression(body.AsBinaryExpression().Left) {
		return true
	}
	write := body.AsBinaryExpression()
	tc := c.ctx.TypeChecker
	if ast.IsPrimitiveLiteralValue(write.Right, true) && tc.IsTypeAssignableTo(tc.GetTypeAtLocation(write.Right), narrowed) {
		return false
	}
	left := c.initializer(write.Left.Expression())
	right := c.initializer(ref.Expression())
	return !ast.IsObjectLiteralExpression(left) || !ast.IsObjectLiteralExpression(right) || left == right
}

func (c *analysis) recordWrite(target, write *ast.Node) {
	id := ast.SkipOuterExpressions(target, ast.OEKParentheses|ast.OEKAssertions)
	assigns := ast.IsAssignmentExpression(write, true) || ast.IsLogicalOrCoalescingAssignmentExpression(write)
	if ast.IsAccessExpression(id) {
		m := mutation{receiver: id.Expression(), key: ast.GetElementOrPropertyAccessName(id)}
		if assigns {
			m.values = []*ast.Node{write.AsBinaryExpression().Right}
		}
		c.targets = append(c.targets, m)
		return
	}
	symbol := c.localBinding(id)
	if symbol == nil {
		return
	}
	decl := symbol.ValueDeclaration()
	if assigns || ast.IsForOfStatement(write) {
		c.sources[decl] = append(c.sources[decl], write)
	}
	// A nil scope means another call can change the variable.
	if _, seen := c.writes[symbol]; !seen {
		c.writes[symbol] = variableScope(decl)
	}
	if c.writes[symbol] != variableScope(id) {
		c.writes[symbol] = nil
	}
}

// TypeScript can keep a variable narrowed across a call that changes it
// (microsoft/TypeScript#9998). Only a direct return lets us substitute its declared type.
func (c *analysis) resolveCapturedVariables(node *ast.Node, expressions []typedNode) bool {
	c.indexFile()
	if len(c.writes) == 0 {
		return true
	}
	tc := c.ctx.TypeChecker
	var visit func(*ast.Node) bool
	visit = func(ref *ast.Node) bool {
		if !ast.IsIdentifier(ref) {
			return !(ref.Parent == node && ast.IsComputedPropertyName(ref)) && ref.ForEachChild(visit)
		}
		if ast.IsRightSideOfPropertyAccess(ref) || (!ast.IsExpressionNode(ref) && !ast.IsShorthandPropertyAssignment(ref.Parent)) {
			return false
		}
		symbol := utils.GetVariableSymbol(tc, ref)
		scope, written := c.writes[symbol]
		if !written || scope == variableScope(ref) {
			return false
		}
		declared := tc.GetTypeAtLocation(symbol.ValueDeclaration().Name())
		if tc.GetTypeAtLocation(ref) == declared {
			return false
		}
		// Both traversals visit return expressions in source order.
		for len(expressions) > 0 && expressions[0].node != ref {
			expressions = expressions[1:]
		}
		if len(expressions) == 0 {
			return true
		}
		expressions[0].typ = declared
		return false
	}
	return !node.ForEachChild(visit)
}
