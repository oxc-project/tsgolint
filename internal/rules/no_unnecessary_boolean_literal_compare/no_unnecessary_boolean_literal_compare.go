package no_unnecessary_boolean_literal_compare

import (
	"strings"

	"github.com/microsoft/TypeScript/tsc/shim/ast"
	"github.com/microsoft/TypeScript/tsc/shim/checker"
	"github.com/microsoft/TypeScript/tsc/shim/core"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

func buildComparingNullableToFalseMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "comparingNullableToFalse",
		Description: "This expression unnecessarily compares a nullable boolean value to false instead of using the ?? operator to provide a default.",
	}
}
func buildComparingNullableToTrueDirectMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "comparingNullableToTrueDirect",
		Description: "This expression unnecessarily compares a nullable boolean value to true instead of using it directly.",
	}
}
func buildComparingNullableToTrueNegatedMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "comparingNullableToTrueNegated",
		Description: "This expression unnecessarily compares a nullable boolean value to true instead of negating it.",
	}
}
func buildDirectMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "direct",
		Description: "This expression unnecessarily compares a boolean value to a boolean instead of using it directly.",
	}
}
func buildNegatedMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "negated",
		Description: "This expression unnecessarily compares a boolean value to a boolean instead of negating it.",
	}
}
func buildNoStrictNullCheckMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "noStrictNullCheck",
		Description: "This rule requires the `strictNullChecks` compiler option to be turned on to function correctly.",
	}
}

type booleanComparison struct {
	expression                  *ast.Expression
	literalBooleanInComparison  bool
	negated                     bool
	expressionIsNullableBoolean bool
}

func isBooleanType(t *checker.Type) bool {
	return utils.IsTypeFlagSet(t, checker.TypeFlagsBooleanLike)
}

func isConditionalTest(node *ast.Node) bool {
	for parent := node.Parent; parent != nil; parent = node.Parent {
		switch parent.Kind {
		case ast.KindParenthesizedExpression:
		case ast.KindBinaryExpression:
			operator := parent.AsBinaryExpression().OperatorToken.Kind
			if operator != ast.KindAmpersandAmpersandToken && operator != ast.KindBarBarToken {
				return false
			}
		case ast.KindIfStatement:
			return parent.AsIfStatement().Expression == node
		case ast.KindWhileStatement:
			return parent.AsWhileStatement().Expression == node
		case ast.KindDoStatement:
			return parent.AsDoStatement().Expression == node
		case ast.KindForStatement:
			return parent.AsForStatement().Condition == node
		case ast.KindConditionalExpression:
			return parent.AsConditionalExpression().Condition == node
		case ast.KindPrefixUnaryExpression:
			return parent.AsPrefixUnaryExpression().Operator == ast.KindExclamationToken
		default:
			return false
		}
		node = parent
	}
	return false
}

var NoUnnecessaryBooleanLiteralCompareRule = rule.Rule{
	Name: "no-unnecessary-boolean-literal-compare",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		opts := utils.UnmarshalOptions[NoUnnecessaryBooleanLiteralCompareOptions](options, "no-unnecessary-boolean-literal-compare")

		compilerOptions := ctx.Program.Options()
		isStrictNullChecks := utils.IsStrictCompilerOptionEnabled(
			compilerOptions,
			compilerOptions.StrictNullChecks,
		)

		if !isStrictNullChecks {
			ctx.ReportRange(core.NewTextRange(0, 0), buildNoStrictNullCheckMessage())
		}

		/**
		 * checks if the expressionType is a union that
		 *   1) contains at least one nullish type (null or undefined)
		 *   2) contains at least once boolean type (true or false or boolean)
		 *   3) does not contain any types besides nullish and boolean types
		 */
		isNullableBoolean := func(t *checker.Type) bool {
			if !utils.IsUnionType(t) {
				return false
			}

			types := t.Types()
			nonNullishTypes := utils.Filter(types, func(part *checker.Type) bool {
				return !utils.IsTypeFlagSet(part, checker.TypeFlagsUndefined|checker.TypeFlagsNull)
			})
			return len(nonNullishTypes) > 0 && len(nonNullishTypes) < len(types) && utils.Every(nonNullishTypes, isBooleanType)
		}

		getBooleanComparison := func(node *ast.BinaryExpression) (booleanComparison, bool) {
			res := booleanComparison{}
			if node.OperatorToken.Kind == ast.KindExclamationEqualsToken || node.OperatorToken.Kind == ast.KindExclamationEqualsEqualsToken {
				res.negated = true
			} else if node.OperatorToken.Kind != ast.KindEqualsEqualsToken && node.OperatorToken.Kind != ast.KindEqualsEqualsEqualsToken {
				return res, false
			}

			deconstruct := func(against, expression *ast.Node) bool {
				if against.Kind == ast.KindTrueKeyword {
					res.literalBooleanInComparison = true
				} else if against.Kind != ast.KindFalseKeyword {
					return false
				}
				res.expression = expression
				return true
			}

			if !deconstruct(ast.SkipParentheses(node.Right), node.Left) && !deconstruct(ast.SkipParentheses(node.Left), node.Right) {
				return res, false
			}

			constraintType, isTypeParameter := utils.GetConstraintInfo(ctx.TypeChecker, ctx.TypeChecker.GetTypeAtLocation(res.expression))

			if isTypeParameter && constraintType == nil {
				return res, false
			}

			if isBooleanType(constraintType) {
				return res, true
			}

			if isNullableBoolean(constraintType) {
				res.expressionIsNullableBoolean = true
				return res, true
			}

			return res, false
		}

		return rule.RuleListeners{
			ast.KindBinaryExpression: func(node *ast.Node) {
				comparison, found := getBooleanComparison(node.AsBinaryExpression())
				if !found {
					return
				}

				if comparison.expressionIsNullableBoolean && ((comparison.literalBooleanInComparison && opts.AllowComparingNullableBooleansToTrue) || (!comparison.literalBooleanInComparison && opts.AllowComparingNullableBooleansToFalse)) {
					return
				}

				var msg rule.RuleMessage
				if comparison.expressionIsNullableBoolean {
					if comparison.literalBooleanInComparison {
						if comparison.negated {
							msg = buildComparingNullableToTrueNegatedMessage()
						} else {
							msg = buildComparingNullableToTrueDirectMessage()
						}
					} else {
						msg = buildComparingNullableToFalseMessage()
					}
				} else if comparison.negated {
					msg = buildNegatedMessage()
				} else {
					msg = buildDirectMessage()
				}

				ctx.ReportNodeWithFixes(node, msg, func() []rule.RuleFix {
					parent := node.Parent
					for ast.IsParenthesizedExpression(parent) {
						parent = parent.Parent
					}
					isUnaryNegation := ast.IsPrefixUnaryExpression(parent) && parent.AsPrefixUnaryExpression().Operator == ast.KindExclamationToken

					shouldNegate := comparison.negated != comparison.literalBooleanInComparison

					mutatedNode := node
					if isUnaryNegation {
						mutatedNode = parent
					}

					if comparison.expressionIsNullableBoolean && comparison.literalBooleanInComparison &&
						shouldNegate != isUnaryNegation && !isConditionalTest(mutatedNode) {
						text := strings.TrimSpace(ctx.SourceFile.Text()[comparison.expression.Pos():comparison.expression.End()])
						if !utils.IsStrongPrecedenceNode(comparison.expression) {
							text = "(" + text + ")"
						}
						// Coercion preserves both the boolean result and TypeScript's narrowing.
						return []rule.RuleFix{rule.RuleFixReplace(ctx.SourceFile, mutatedNode, "(!!"+text+")")}
					}

					fixes := make([]rule.RuleFix, 0, 6)

					fixes = append(fixes, rule.RuleFixReplace(ctx.SourceFile, mutatedNode, ctx.SourceFile.Text()[comparison.expression.Pos():comparison.expression.End()]))

					if shouldNegate == isUnaryNegation {
						fixes = append(fixes, rule.RuleFixInsertBefore(ctx.SourceFile, mutatedNode, "!"))

						if !utils.IsStrongPrecedenceNode(comparison.expression) {
							fixes = append(fixes, rule.RuleFixInsertBefore(ctx.SourceFile, mutatedNode, "("), rule.RuleFixInsertAfter(mutatedNode, ")"))
						}
					}

					if comparison.expressionIsNullableBoolean && !comparison.literalBooleanInComparison {
						fixes = append(fixes, rule.RuleFixInsertBefore(ctx.SourceFile, mutatedNode, "("), rule.RuleFixInsertAfter(mutatedNode, " ?? true)"))
					}
					return fixes
				})
			},
		}
	},
}
