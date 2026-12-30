package no_misleading_return_type

import (
	"slices"

	"github.com/microsoft/TypeScript/tsc/shim/ast"
	"github.com/microsoft/TypeScript/tsc/shim/checker"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

func (c *analysis) returnedTypes(node, annotation *ast.Node, async bool) []*checker.Type {
	tc := c.ctx.TypeChecker
	body := node.Body()
	var expressions []typedNode
	implicit := false
	if ast.IsBlock(body) {
		implicit = node.Flags&ast.NodeFlagsHasImplicitReturn != 0
		ast.ForEachReturnStatement(body, func(stmt *ast.Node) bool {
			if expr := stmt.Expression(); expr != nil {
				expressions = append(expressions, typedNode{node: ast.SkipParentheses(expr)})
			} else {
				implicit = true
			}
			return false
		})
	} else {
		expressions = append(expressions, typedNode{node: ast.SkipParentheses(body)})
	}
	if len(expressions) == 0 || !c.resolveCapturedVariables(node, expressions) {
		return nil
	}
	returned := make([]*checker.Type, 0, len(expressions)+1)
	if implicit {
		returned = append(returned, tc.GetUndefinedType())
	}
	var declared *checker.Type
	checkIndexedAccess := !c.ctx.Program.Options().NoUncheckedIndexedAccess.IsTrue()
	for _, result := range expressions {
		expr, t := result.node, result.typ
		if t == nil {
			t = tc.GetTypeAtLocation(expr)
		}
		returned = append(returned, c.resolve(t, async))
		if declared := c.propertyAfterCalls(c.returnedValue(expr), t); declared != nil {
			if utils.IsTypeFlagSet(t, checker.TypeFlagsNullable) {
				return nil
			}
			returned = append(returned, c.resolve(declared, async))
		}
		if !checkIndexedAccess {
			continue
		}
		for _, extra := range c.uncheckedTypes(expr) {
			if declared == nil {
				declared = c.resolve(tc.GetTypeAtLocation(annotation), async)
			}
			if resolved := c.resolve(extra, async); tc.IsTypeAssignableTo(resolved, declared) {
				returned = append(returned, resolved)
			}
		}
	}
	return constituents(returned)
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

func (c *analysis) canShortCircuit(node *ast.Node) bool {
	for utils.IsAccessExpression(node) {
		if node.QuestionDotToken() != nil {
			return utils.Some(c.uncheckedTypes(node.Expression()), utils.HasNullableTypeFlags)
		}
		node = node.Expression()
	}
	return false
}

// Without noUncheckedIndexedAccess, TypeScript can miss the fallback in values[0] ?? null.
func (c *analysis) uncheckedTypes(node *ast.Node) []*checker.Type {
	node = c.returnedValue(ast.SkipParentheses(node))
	tc := c.ctx.TypeChecker
	switch node.Kind {
	case ast.KindCallExpression, ast.KindPropertyAccessExpression, ast.KindElementAccessExpression:
		if (!ast.IsCallExpression(node) && c.uncheckedIndex(node)) || c.canShortCircuit(node) {
			return []*checker.Type{tc.GetUndefinedType()}
		}
	case ast.KindAwaitExpression:
		return c.uncheckedTypes(node.Expression())
	case ast.KindConditionalExpression:
		conditional := node.AsConditionalExpression()
		return append(c.uncheckedTypes(conditional.WhenTrue), c.uncheckedTypes(conditional.WhenFalse)...)
	case ast.KindBinaryExpression:
		binary := node.AsBinaryExpression()
		switch binary.OperatorToken.Kind {
		case ast.KindAmpersandAmpersandToken, ast.KindQuestionQuestionToken, ast.KindBarBarToken:
			left := c.uncheckedTypes(binary.Left)
			if binary.OperatorToken.Kind != ast.KindAmpersandAmpersandToken && len(left) > 0 {
				left = slices.DeleteFunc(left, utils.HasNullableTypeFlags)
				left = append(left, utils.UnionTypeParts(tc.GetTypeAtLocation(binary.Right))...)
			}
			return append(left, c.uncheckedTypes(binary.Right)...)
		}
	}
	return nil
}
