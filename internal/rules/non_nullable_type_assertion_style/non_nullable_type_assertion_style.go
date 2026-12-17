package non_nullable_type_assertion_style

import (
	"github.com/microsoft/TypeScript/tsc/shim/ast"
	"github.com/microsoft/TypeScript/tsc/shim/checker"
	"github.com/microsoft/TypeScript/tsc/shim/core"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

func buildPreferNonNullAssertionMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "preferNonNullAssertion",
		Description: "Use a ! assertion to more succinctly remove null and undefined from the type.",
	}
}

var NonNullableTypeAssertionStyleRule = rule.Rule{
	Name: "non-nullable-type-assertion-style",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		getTypesIfNotLoose := func(node *ast.Node) []*checker.Type {
			t := ctx.TypeChecker.GetTypeAtLocation(node)
			if utils.IsTypeFlagSet(t, checker.TypeFlagsAny|checker.TypeFlagsUnknown) {
				return nil
			}
			return utils.UnionTypeParts(t)
		}

		couldBeNullable := func(t *checker.Type) bool {
			if utils.IsTypeParameter(t) {
				t = checker.Checker_getBaseConstraintOfType(ctx.TypeChecker, t)
				if t == nil {
					return true
				}
			}
			for _, p := range utils.UnionTypeParts(t) {
				if utils.IsTypeFlagSet(p, checker.TypeFlagsNullable) {
					return true
				}
			}
			return false
		}

		checkAssertion := func(node *ast.Node) {
			if ast.IsConstAssertion(node) {
				return
			}
			// A JSDoc cast in a JavaScript file (`/** @type {T} */ (x)`, reparsed as an
			// as-expression) has no non-null assertion to prefer: `x!` is not JavaScript.
			// typescript-eslint never sees these casts at all.
			if ast.IsInJSFile(node) {
				return
			}

			expression := node.Expression()
			originalTypes := getTypesIfNotLoose(expression)
			if originalTypes == nil {
				return
			}

			typeAnnotation := node.Type()
			assertedTypes := getTypesIfNotLoose(typeAnnotation)
			if assertedTypes == nil {
				return
			}

			nonNullableOriginalType := utils.NewSetWithSizeHint[*checker.Type](len(originalTypes))
			for _, t := range originalTypes {
				if !utils.IsTypeFlagSet(t, checker.TypeFlagsNullable) {
					nonNullableOriginalType.Add(t)
				}
			}
			if nonNullableOriginalType.Len() == len(originalTypes) {
				return
			}

			assertedTypesSet := utils.NewSetWithSizeHint[*checker.Type](len(assertedTypes))
			for _, t := range assertedTypes {
				if couldBeNullable(t) || !nonNullableOriginalType.Has(t) {
					return
				}
				assertedTypesSet.Add(t)
			}

			for originalType := range nonNullableOriginalType.Keys() {
				if !assertedTypesSet.Has(originalType) {
					return
				}
			}

			higherPrecedenceThanUnary := ast.GetExpressionPrecedence(expression) > ast.OperatorPrecedenceUnary

			var removeRange core.TextRange
			if ast.IsAssertionExpression(node) {
				removeRange = node.Loc.WithPos(expression.End())
			} else {
				removeRange = node.Loc.WithEnd(expression.Pos())
			}
			fixes := []rule.RuleFix{rule.RuleFixRemoveRange(removeRange)}
			if higherPrecedenceThanUnary {
				fixes = append(fixes, rule.RuleFixInsertAfter(expression, "!"))
			} else {
				fixes = append(fixes, rule.RuleFixInsertBefore(ctx.SourceFile, expression, "("), rule.RuleFixInsertAfter(expression, ")!"))
			}
			ctx.ReportNodeWithSuggestions(node, buildPreferNonNullAssertionMessage(), func() []rule.RuleSuggestion {
				return []rule.RuleSuggestion{{
					Message:  buildPreferNonNullAssertionMessage(),
					FixesArr: fixes,
				}}
			})
		}

		return rule.RuleListeners{
			ast.KindAsExpression:            checkAssertion,
			ast.KindTypeAssertionExpression: checkAssertion,
		}
	},
}
