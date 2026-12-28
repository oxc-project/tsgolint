package no_unsafe_unary_minus

import (
	"fmt"

	"github.com/microsoft/TypeScript/tsc/shim/ast"
	"github.com/microsoft/TypeScript/tsc/shim/checker"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

func buildUnaryMinusMessage(t string) rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "unaryMinus",
		Description: fmt.Sprintf("Argument of unary negation should be assignable to number | bigint but is %v instead.", t),
	}
}

func isSafeUnaryMinusType(t *checker.Type) bool {
	if utils.IsTypeFlagSet(t, checker.TypeFlagsAny|checker.TypeFlagsNever|checker.TypeFlagsBigIntLike|checker.TypeFlagsNumberLike) {
		return true
	}
	// Branded numbers and bigints are intersections, but they are still numeric values.
	if utils.IsIntersectionType(t) {
		for _, part := range t.Types() {
			if utils.IsTypeFlagSet(part, checker.TypeFlagsBigIntLike|checker.TypeFlagsNumberLike) {
				return true
			}
		}
	}
	return false
}

var NoUnsafeUnaryMinusRule = rule.Rule{
	Name: "no-unsafe-unary-minus",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		return rule.RuleListeners{
			ast.KindPrefixUnaryExpression: func(node *ast.Node) {
				expr := node.AsPrefixUnaryExpression()

				if expr.Operator != ast.KindMinusToken {
					return
				}

				operand := ast.SkipParentheses(expr.Operand)
				if ast.IsNumericLiteral(operand) || ast.IsBigIntLiteral(operand) {
					return
				}

				argType := utils.GetConstrainedTypeAtLocation(ctx.TypeChecker, expr.Operand)

				for _, t := range utils.UnionTypeParts(argType) {
					if !isSafeUnaryMinusType(t) {
						ctx.ReportNode(node, buildUnaryMinusMessage(ctx.TypeChecker.TypeToString(t)))
						break
					}
				}
			},
		}
	},
}
