package restrict_template_expressions

import (
	"fmt"

	"github.com/microsoft/TypeScript/tsc/shim/ast"
	"github.com/microsoft/TypeScript/tsc/shim/checker"
	"github.com/microsoft/TypeScript/tsc/shim/core"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

func buildInvalidTypeDiagnostic(diagnosticRange core.TextRange, t string) rule.RuleDiagnostic {
	return rule.RuleDiagnostic{
		Range: diagnosticRange,
		Message: rule.RuleMessage{
			Id:          "invalidType",
			Description: "Invalid type used in template literal expression.",
		},
		LabeledRanges: []rule.RuleLabeledRange{
			{
				Label: fmt.Sprintf("Type: %v", t),
				Range: diagnosticRange,
			},
		},
	}
}

var RestrictTemplateExpressionsRule = rule.Rule{
	Name: "restrict-template-expressions",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		opts := utils.UnmarshalOptions[RestrictTemplateExpressionsOptions](options, "restrict-template-expressions")

		allowedFlags := checker.TypeFlagsStringLike
		if opts.AllowAny {
			allowedFlags |= checker.TypeFlagsAny
		}
		if opts.AllowBoolean {
			allowedFlags |= checker.TypeFlagsBooleanLike
		}
		if opts.AllowNullish {
			allowedFlags |= checker.TypeFlagsNullable
		}
		if opts.AllowNumber {
			allowedFlags |= checker.TypeFlagsNumberLike | checker.TypeFlagsBigIntLike
		}
		if opts.AllowNever {
			allowedFlags |= checker.TypeFlagsNever
		}

		globalRegexpType := checker.Checker_getGlobalType(ctx.TypeChecker, "RegExp", 0, false)

		var activeArrays map[*checker.Type]struct{}
		var isTypeAllowed func(innerType *checker.Type) bool
		isTypeAllowed = func(innerType *checker.Type) bool {
			return utils.Every(utils.UnionTypeParts(innerType), func(t *checker.Type) bool {
				return utils.Some(utils.IntersectionTypeParts(t), func(t *checker.Type) bool {
					if utils.IsTypeFlagSet(t, allowedFlags) ||
						(opts.AllowRegExp && t == globalRegexpType) ||
						(len(opts.Allow) > 0 && utils.MatchesTypeOrBaseType(ctx.TypeChecker, t, func(t *checker.Type) bool {
							return utils.TypeMatchesSomeSpecifier(t, opts.Allow, ctx.Program)
						})) {
						return true
					}
					if !opts.AllowArray || !checker.Checker_isArrayOrTupleType(ctx.TypeChecker, t) {
						return false
					}
					if _, active := activeArrays[t]; active {
						return true
					}
					if activeArrays == nil {
						activeArrays = make(map[*checker.Type]struct{})
					}
					activeArrays[t] = struct{}{}
					defer delete(activeArrays, t)
					return isTypeAllowed(utils.GetNumberIndexType(ctx.TypeChecker, t))
				})
			})
		}

		return rule.RuleListeners{
			ast.KindTemplateExpression: func(node *ast.Node) {
				// don't check tagged template literals
				if ast.IsTaggedTemplateExpression(node.Parent) {
					return
				}

				for _, span := range node.AsTemplateExpression().TemplateSpans.Nodes {
					expression := span.Expression()
					expressionType := utils.GetConstrainedTypeAtLocation(
						ctx.TypeChecker,
						expression,
					)
					if !isTypeAllowed(expressionType) {
						diagnosticRange := utils.TrimNodeTextRange(ctx.SourceFile, expression)
						ctx.ReportDiagnostic(buildInvalidTypeDiagnostic(
							diagnosticRange,
							ctx.TypeChecker.TypeToString(expressionType),
						))
					}
				}
			},
		}
	},
}
