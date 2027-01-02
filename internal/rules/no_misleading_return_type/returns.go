package no_misleading_return_type

import (
	"cmp"
	"slices"

	"github.com/microsoft/TypeScript/tsc/shim/ast"
	"github.com/microsoft/TypeScript/tsc/shim/checker"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

func visitReturns(body *ast.Node, visit func(*ast.Node) bool) {
	if body != nil && ast.IsBlock(body) {
		ast.ForEachReturnStatement(body, func(stmt *ast.Node) bool { return visit(stmt.Expression()) })
	} else {
		visit(body)
	}
}

func (c *analysis) checkReturns(node, annotation *ast.Node, async bool) {
	tc := c.ctx.TypeChecker
	body := node.Body()
	var expressions []typedNode
	implicit := ast.IsBlock(body) && node.Flags&ast.NodeFlagsHasImplicitReturn != 0
	visitReturns(body, func(expr *ast.Node) bool {
		if expr == nil {
			implicit = true
		} else {
			expressions = append(expressions, typedNode{node: ast.SkipParentheses(expr)})
		}
		return false
	})
	if len(expressions) == 0 || !c.resolveCapturedVariables(node, expressions) {
		return
	}
	returned := make([]*checker.Type, 0, len(expressions)+1)
	if implicit {
		returned = append(returned, tc.GetUndefinedType())
	}
	checkIndexes := !c.ctx.Program.Options().NoUncheckedIndexedAccess.IsTrue()
	var declared *checker.Type
	for _, result := range expressions {
		t := cmp.Or(result.typ, tc.GetTypeAtLocation(result.node))
		ref := c.returnedValue(result.node)
		returned = append(returned, c.resolve(t, async))
		if property := c.propertyAfterCalls(ref, t); property != nil {
			if utils.IsTypeFlagSet(t, checker.TypeFlagsNullable) {
				return
			}
			returned = append(returned, c.resolve(property, async))
		}
		if !checkIndexes {
			continue
		}
		for _, extra := range c.uncheckedTypes(ref) {
			if declared == nil {
				declared = c.resolve(tc.GetTypeAtLocation(annotation), async)
			}
			if resolved := c.resolve(extra, async); tc.IsTypeAssignableTo(resolved, declared) {
				returned = append(returned, resolved)
			}
		}
	}
	c.checkConstituents(annotation, returned, async)
}

func (c *analysis) uncheckedIndex(node *ast.Node) bool {
	tc := c.ctx.TypeChecker
	object := utils.GetConstrainedTypeAtLocation(tc, node.Expression())
	var name string
	var known bool
	return utils.SomeUnionTypePart(object, func(t *checker.Type) bool {
		if len(tc.GetIndexInfosOfType(t)) == 0 {
			return false
		}
		if !known {
			name, known = c.memberName(node)
		}
		return !known || tc.GetPropertyOfType(t, name) == nil
	})
}

// Without noUncheckedIndexedAccess, TypeScript can miss the fallback in values[0] ?? null.
func (c *analysis) uncheckedTypes(node *ast.Node) []*checker.Type {
	node = c.returnedValue(ast.SkipParentheses(node))
	tc := c.ctx.TypeChecker
	switch {
	case ast.IsAccessExpression(node) && c.uncheckedIndex(node):
		return []*checker.Type{tc.GetUndefinedType()}
	case ast.IsOptionalChain(node):
		for utils.IsAccessExpression(node) && node.QuestionDotToken() == nil {
			node = node.Expression()
		}
		if ast.IsOptionalChainRoot(node) && utils.Some(c.uncheckedTypes(node.Expression()), utils.HasNullableTypeFlags) {
			return []*checker.Type{tc.GetUndefinedType()}
		}
	case ast.IsAwaitExpression(node):
		return c.uncheckedTypes(node.Expression())
	case ast.IsConditionalExpression(node):
		conditional := node.AsConditionalExpression()
		return append(c.uncheckedTypes(conditional.WhenTrue), c.uncheckedTypes(conditional.WhenFalse)...)
	case ast.IsLogicalOrCoalescingBinaryExpression(node):
		binary := node.AsBinaryExpression()
		left := c.uncheckedTypes(binary.Left)
		if binary.OperatorToken.Kind != ast.KindAmpersandAmpersandToken && len(left) > 0 {
			left = slices.DeleteFunc(left, utils.HasNullableTypeFlags)
			left = append(left, utils.UnionTypeParts(tc.GetTypeAtLocation(binary.Right))...)
		}
		return append(left, c.uncheckedTypes(binary.Right)...)
	}
	return nil
}
