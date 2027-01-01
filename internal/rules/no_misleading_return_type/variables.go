package no_misleading_return_type

import (
	"github.com/microsoft/TypeScript/tsc/shim/ast"
	"github.com/microsoft/TypeScript/tsc/shim/checker"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

// Subclasses and writes to captured variables can appear after the function.
func (c *analysis) indexFile() {
	if c.writes != nil {
		return
	}
	c.writes = make(map[*ast.Symbol]*ast.Node)

	var signatures []*ast.Node
	var visit func(*ast.Node) bool
	visit = func(node *ast.Node) bool {
		node.ForEachChild(visit)
		switch node.Kind {
		case ast.KindIdentifier, ast.KindAsExpression, ast.KindTypeAssertionExpression, ast.KindSatisfiesExpression,
			ast.KindPropertyAccessExpression, ast.KindElementAccessExpression:
			if ast.IsAssignmentTarget(node) {
				c.recordWrite(node)
			} else if ast.IsAccessExpression(node) {
				c.recordEffect(node)
			}
		case ast.KindDeleteExpression:
			c.recordWrite(node.Expression())
		case ast.KindArrayLiteralExpression, ast.KindPropertyAssignment, ast.KindShorthandPropertyAssignment,
			ast.KindCallExpression, ast.KindNewExpression, ast.KindVariableDeclaration:
			c.recordEffect(node)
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
		return false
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

func isDeclarationFlow(flow *ast.FlowNode) bool {
	return flow != nil && flow.Flags&ast.FlowFlagsAssignment != 0 && flow.Node != nil && ast.IsVariableDeclaration(flow.Node)
}

// A write or a branch between the initializer and the return makes the alias ambiguous.
func (c *analysis) returnedValue(ref *ast.Node) *ast.Node {
	for ast.IsIdentifier(ref) {
		d := utils.GetVariableDeclaration(c.localBinding(ref), c.ctx.SourceFile)
		if d == nil {
			return ref
		}
		init := ast.SkipParentheses(d.Initializer())
		if !ast.IsIdentifier(init) && !ast.IsAccessExpression(init) {
			return ref
		}
		f := ref.FlowNodeData().FlowNode
		for f != nil && f.Node != d && (isDeclarationFlow(f) || f.Flags&ast.FlowFlagsCall != 0) {
			f = f.Antecedent
		}
		if f == nil || f.Node != d {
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
		if sig := tc.GetResolvedSignature(flow.Node); sig == nil || c.mayChangeProperty(sig.Declaration(), ref, narrowed) {
			return declared
		}
	}
	return nil
}

func (c *analysis) mayChangeProperty(fn, ref *ast.Node, narrowed *checker.Type) bool {
	if c.isReadOnlyCall(fn) {
		return false
	}
	body := singleExpression(fn)
	if body == nil || !ast.IsAssignmentExpression(body, true) || !ast.IsAccessExpression(body.AsBinaryExpression().Left) {
		return true
	}
	write := body.AsBinaryExpression()
	tc := c.ctx.TypeChecker
	if ast.IsPrimitiveLiteralValue(write.Right, true) && tc.IsTypeAssignableTo(tc.GetTypeAtLocation(write.Right), narrowed) {
		return false
	}
	left := utils.GetConstantVariableInitializer(tc, unwrap(write.Left.Expression()))
	right := utils.GetConstantVariableInitializer(tc, unwrap(ref.Expression()))
	return left == nil || right == nil || !ast.IsObjectLiteralExpression(unwrap(left)) || !ast.IsObjectLiteralExpression(unwrap(right)) || left == right
}

// eslint-utils treats computed keys as part of the assignment target.
func (c *analysis) invalidateKey(node *ast.Node) bool {
	if decl := utils.GetVariableDeclaration(c.localBinding(node), c.ctx.SourceFile); decl != nil {
		c.nonStatic.Add(unwrap(decl.Initializer()))
	}
	return (ast.IsAccessExpression(node) || ast.IsParenthesizedExpression(node)) && node.ForEachChild(c.invalidateKey)
}

// Group effects by function in source order, including nested calls before their callers.
func (c *analysis) recordEffect(node *ast.Node) {
	fn := ast.GetContainingFunction(node)
	if fn != nil && len(c.effects.Get(fn)) == 0 {
		c.functions = append(c.functions, fn)
	}
	c.effects.Add(fn, node)
}

func (c *analysis) recordWrite(target *ast.Node) {
	id := ast.SkipOuterExpressions(target, ast.OEKParentheses|ast.OEKAssertions)
	c.recordEffect(id)
	if ast.IsAccessExpression(id) {
		switch ast.WalkUpParenthesizedExpressions(id.Parent).Kind {
		case ast.KindBinaryExpression, ast.KindPrefixUnaryExpression, ast.KindPostfixUnaryExpression:
			id.ForEachChild(c.invalidateKey)
		}
		return
	}
	symbol := c.localBinding(id)
	if symbol == nil {
		return
	}
	decl := symbol.ValueDeclaration()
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
		if ast.IsRightSideOfPropertyAccess(ref) || !ast.IsExpressionNode(ref) && !ast.IsShorthandPropertyAssignment(ref.Parent) {
			return false
		}
		symbol := utils.GetVariableSymbol(tc, ref)
		if scope, written := c.writes[symbol]; !written || scope == variableScope(ref) {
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
