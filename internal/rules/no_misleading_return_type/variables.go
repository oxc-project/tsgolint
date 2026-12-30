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
		switch node.Kind {
		case ast.KindIdentifier, ast.KindAsExpression, ast.KindTypeAssertionExpression, ast.KindSatisfiesExpression:
			if ast.GetAssignmentTarget(node) != nil {
				c.recordWrite(node)
			}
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

func (c *analysis) localBinding(id *ast.Node) *ast.Symbol {
	if !ast.IsIdentifier(id) {
		return nil
	}
	symbol := utils.GetVariableSymbol(c.ctx.TypeChecker, id)
	if symbol == nil {
		return nil
	}
	decl := symbol.ValueDeclaration()
	if decl == nil || !ast.IsDeclarationBindingElement(decl) || ast.GetSourceFileOfNode(decl) != c.ctx.SourceFile {
		return nil
	}
	return symbol
}

func (c *analysis) recordWrite(target *ast.Node) {
	id := ast.SkipOuterExpressions(target, ast.OEKParentheses|ast.OEKAssertions)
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
func (c *analysis) declaredVariableTypes(node *ast.Node, expressions []*ast.Node) (map[*ast.Node]*checker.Type, bool) {
	c.indexFile()
	if len(c.writes) == 0 {
		return nil, true
	}
	var overrides map[*ast.Node]*checker.Type
	var visit func(*ast.Node) bool
	visit = func(ref *ast.Node) bool {
		if ref.Parent == node && ast.IsComputedPropertyName(ref) {
			return false
		}
		if !ast.IsIdentifier(ref) {
			return ref.ForEachChild(visit)
		}
		if ast.IsRightSideOfPropertyAccess(ref) || (!ast.IsExpressionNode(ref) && !ast.IsShorthandPropertyAssignment(ref.Parent)) {
			return false
		}
		symbol := utils.GetVariableSymbol(c.ctx.TypeChecker, ref)
		scope, written := c.writes[symbol]
		if !written || scope == variableScope(ref) {
			return false
		}
		declared := c.ctx.TypeChecker.GetTypeAtLocation(symbol.ValueDeclaration().Name())
		if c.ctx.TypeChecker.GetTypeAtLocation(ref) == declared {
			return false
		}
		if overrides == nil {
			overrides = make(map[*ast.Node]*checker.Type, len(expressions))
			for _, expr := range expressions {
				overrides[expr] = nil
			}
		}
		if _, returned := overrides[ref]; !returned {
			return true
		}
		overrides[ref] = declared
		return false
	}
	if node.ForEachChild(visit) {
		return nil, false
	}
	return overrides, true
}
