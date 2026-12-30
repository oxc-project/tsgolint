package no_misleading_return_type

import (
	"strings"

	"github.com/microsoft/TypeScript/tsc/shim/ast"
	"github.com/microsoft/TypeScript/tsc/shim/checker"
	"github.com/microsoft/TypeScript/tsc/shim/jsnum"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

// typescript-eslint matches overloads by class and key, even across static
// and instance members with distinct symbols.
type overloadKey struct {
	class *ast.Node
	kind  keyKind
	name  string
}

func (c *analysis) overloadKey(member *ast.Node) overloadKey {
	if ast.IsConstructorDeclaration(member) {
		return overloadKey{member.Parent, scalarKey, "constructor"}
	}
	name := member.Name()
	if ast.IsPrivateIdentifier(name) {
		return overloadKey{member.Parent, scalarKey, strings.TrimPrefix(name.Text(), "#")}
	}
	value := c.propertyName(name)
	switch value.kind {
	case scalarKey, wellKnownSymbol, registeredSymbol:
		return overloadKey{member.Parent, value.kind, value.String()}
	}
	return overloadKey{class: member.Parent}
}

func (c *analysis) hasOverloadSignature(node *ast.Node) bool {
	symbol := c.ctx.TypeChecker.GetSymbolOfDeclaration(node)
	return symbol != nil && utils.Some(symbol.Declarations(), func(decl *ast.Node) bool {
		return decl.Kind == node.Kind && decl.Parent == node.Parent && decl.Body() == nil
	})
}

func (c *analysis) shouldSkipFunction(node *ast.Node) bool {
	tc := c.ctx.TypeChecker
	switch node.Kind {
	case ast.KindFunctionDeclaration:
		return c.hasOverloadSignature(node)
	case ast.KindGetAccessor:
		// A setter with an unannotated parameter takes its type from the getter.
		if symbol := tc.GetSymbolOfDeclaration(node); symbol != nil {
			setter := ast.GetDeclarationOfKind(symbol, ast.KindSetAccessor)
			if setter != nil && utils.Every(setter.Parameters(), func(param *ast.Node) bool { return param.Type() == nil }) {
				return true
			}
		}
	}

	// Field initializers and object property values have a separate function node.
	member := node
	if parent := ast.WalkUpParenthesizedExpressions(node.Parent); ast.IsPropertyDeclaration(parent) || ast.IsPropertyAssignment(parent) {
		member = parent
	}
	switch {
	case ast.IsClassLike(member.Parent):
		if ast.HasDecorators(member.Parent) || ast.HasSyntacticModifier(member, ast.ModifierFlagsDecorator|ast.ModifierFlagsOverride) {
			return true
		}
		c.indexFile()
		if node == member && c.overloads.Len() != 0 &&
			(c.hasOverloadSignature(node) || c.overloads.Has(c.overloadKey(member))) {
			return true
		}
		if c.mayBeOverridden(member) || c.hasBaseClassMember(member) {
			return true
		}
	case ast.IsObjectLiteralExpression(member.Parent):
		if tc.GetContextualType(member.Parent, checker.ContextFlagsNone) != nil {
			return true
		}
	}
	return tc.GetContextualType(node, checker.ContextFlagsNone) != nil
}

func (c *analysis) mayBeOverridden(member *ast.Node) bool {
	if ast.IsPrivateIdentifier(member.Name()) || ast.HasSyntacticModifier(member, ast.ModifierFlagsPrivate) {
		return false
	}
	class := member.Parent
	if ast.HasAbstractModifier(class) {
		return true
	}

	return c.baseClasses.Has(c.ctx.TypeChecker.GetSymbolOfDeclaration(class))
}

func (c *analysis) hasBaseClassMember(member *ast.Node) bool {
	clauses := utils.GetHeritageClauses(member.Parent)
	if clauses == nil || ast.IsPrivateIdentifier(member.Name()) {
		return false
	}
	tc := c.ctx.TypeChecker
	symbol := tc.GetSymbolOfDeclaration(member)
	if symbol == nil {
		return false
	}
	static := ast.HasStaticModifier(member)
	for _, clause := range clauses.Nodes {
		heritage := clause.AsHeritageClause()
		if static && heritage.Token == ast.KindImplementsKeyword {
			continue
		}
		for _, base := range heritage.Types.Nodes {
			if static {
				base = ast.GetHeritageClauseElementName(base)
			}
			baseType := tc.GetTypeAtLocation(base)
			if tc.GetPropertyOfType(baseType, symbol.Name()) != nil {
				return true
			}
			if !static && c.matchesIndexSignature(baseType, member.Name(), symbol.Name()) {
				return true
			}
		}
	}
	return false
}

func (c *analysis) matchesIndexSignature(base *checker.Type, name *ast.Node, text string) bool {
	tc := c.ctx.TypeChecker
	for _, index := range tc.GetIndexInfosOfType(base) {
		key := index.KeyType()
		if utils.IsTypeFlagSet(key, checker.TypeFlagsString|checker.TypeFlagsNumber) && jsnum.IsNumericLiteralName(text) {
			return true
		}
		if ast.IsComputedPropertyName(name) {
			if tc.IsTypeAssignableTo(tc.GetTypeAtLocation(name.AsComputedPropertyName().Expression), key) {
				return true
			}
		} else if !utils.IsTypeFlagSet(key, checker.TypeFlagsNumber|checker.TypeFlagsESSymbol) {
			// Ordinary names can also match a template literal index signature.
			return true
		}
	}
	return false
}
