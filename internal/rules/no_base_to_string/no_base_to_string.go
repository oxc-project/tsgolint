package no_base_to_string

import (
	"fmt"
	"slices"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/checker"
	"github.com/microsoft/typescript-go/shim/scanner"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

func certaintyToString(certainty usefulness) string {
	switch certainty {
	case usefulnessAlways:
		return "always"
	case usefulnessNever:
		return "will"
	case usefulnessSometimes:
		return "may"
	default:
		panic("unknown certainty")
	}
}

func buildBaseArrayJoinMessage(name string, certainty usefulness) rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "baseArrayJoin",
		Description: fmt.Sprintf("Using `join()` for %v %v use Object's default stringification format ('[object Object]') when stringified.", name, certaintyToString(certainty)),
		Help:        "Consider mapping the values to a meaningful string (e.g. pick a property or call a formatter) before calling `join()`, or implementing a custom `toString()`/`toLocaleString()` on the element type.",
	}
}
func buildBaseToStringMessage(name string, certainty usefulness) rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "baseToString",
		Description: fmt.Sprintf("'%v' %v use Object's default stringification format ('[object Object]') when stringified.", name, certaintyToString(certainty)),
		Help:        "Consider picking a property (e.g. `user.name`), using a formatter (or `JSON.stringify`), or implementing a custom `toString()`/`toLocaleString()` on the type.",
	}
}

type usefulness uint32

const (
	usefulnessAlways usefulness = iota
	usefulnessNever
	usefulnessSometimes
)

type certaintyMemo struct {
	values      map[*checker.Type]usefulness
	depths      map[*checker.Type]int
	cycleDepths []int
}

func newCertaintyMemo() *certaintyMemo {
	return &certaintyMemo{
		values: map[*checker.Type]usefulness{},
		depths: map[*checker.Type]int{},
	}
}

// get returns the certainty of t, computing it if needed. A type that is
// already being computed is treated as always useful, so recursive types
// terminate. A result that relied on this for an enclosing type depends on how
// t was reached, so it is not cached.
func (m *certaintyMemo) get(t *checker.Type, compute func() usefulness) usefulness {
	if certainty, ok := m.values[t]; ok {
		return certainty
	}

	if depth, ok := m.depths[t]; ok {
		m.reachCycle(depth)
		return usefulnessAlways
	}

	depth := len(m.cycleDepths)
	m.depths[t] = depth
	m.cycleDepths = append(m.cycleDepths, depth)
	certainty := compute()
	cycleDepth := m.cycleDepths[depth]
	m.cycleDepths = m.cycleDepths[:depth]
	delete(m.depths, t)

	if cycleDepth < depth {
		m.reachCycle(cycleDepth)
	} else {
		m.values[t] = certainty
	}

	return certainty
}

func (m *certaintyMemo) reachCycle(depth int) {
	if top := len(m.cycleDepths) - 1; top >= 0 {
		m.cycleDepths[top] = min(m.cycleDepths[top], depth)
	}
}

func isIgnoredGenericDeclaration(t *checker.Type, ignoredTypeNames []string) bool {
	symbol := checker.Type_symbol(t)
	if alias := checker.Type_alias(t); alias != nil {
		symbol = alias.Symbol()
	}
	if symbol == nil || len(symbol.Declarations) == 0 || !slices.Contains(ignoredTypeNames, symbol.Name) {
		return false
	}
	declaration := symbol.Declarations[0]
	if !ast.IsTypeAliasDeclaration(declaration) && !ast.IsInterfaceDeclaration(declaration) && !ast.IsClassDeclaration(declaration) {
		return false
	}
	return declaration.TypeParameterList() != nil
}

var NoBaseToStringRule = rule.Rule{
	Name: "no-base-to-string",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		opts := utils.UnmarshalOptions[NoBaseToStringOptions](options, "no-base-to-string")
		toStringMemo := newCertaintyMemo()
		joinMemo := newCertaintyMemo()

		isSymbolToPrimitiveMethod := func(declaration *ast.Node) bool {
			if !ast.IsMethodSignatureDeclaration(declaration) || !ast.IsComputedPropertyName(declaration.Name()) {
				return false
			}
			expression := declaration.Name().Expression()
			if !ast.IsPropertyAccessExpression(expression) {
				return false
			}
			object := expression.Expression()
			name := expression.Name()
			return ast.IsIdentifier(object) && object.Text() == "Symbol" &&
				ast.IsIdentifier(name) && name.Text() == "toPrimitive" &&
				utils.IsSymbolFromDefaultLibrary(ctx.Program, ctx.TypeChecker.GetSymbolAtLocation(object))
		}

		var collectToStringCertainty func(t *checker.Type) usefulness
		var collectJoinCertainty func(t *checker.Type) usefulness

		checkExpression := func(node *ast.Expression, t *checker.Type) {
			node = ast.SkipParentheses(node)
			// TODO(port): boolean, null, etc?
			if ast.IsLiteralExpression(node) {
				return
			}

			if t == nil {
				t = ctx.TypeChecker.GetTypeAtLocation(node)
			}

			certainty := collectToStringCertainty(t)
			if certainty == usefulnessAlways {
				return
			}

			ctx.ReportNode(node, buildBaseToStringMessage(scanner.GetSourceTextOfNodeFromSourceFile(ctx.SourceFile, node, false /* includeTrivia */), certainty))
		}

		checkExpressionForArrayJoin := func(
			node *ast.Node,
			t *checker.Type,
		) {
			node = ast.SkipParentheses(node)
			certainty := collectJoinCertainty(t)

			if certainty == usefulnessAlways {
				return
			}

			ctx.ReportNode(node, buildBaseArrayJoinMessage(scanner.GetSourceTextOfNodeFromSourceFile(ctx.SourceFile, node, false /* includeTrivia */), certainty))
		}

		collectUnionTypeCertainty := func(
			t *checker.Type,
			collectSubTypeCertainty func(t *checker.Type) usefulness,
		) usefulness {
			allNever, allAlways := true, true
			for _, part := range utils.UnionTypeParts(t) {
				certainty := collectSubTypeCertainty(part)
				allNever = allNever && certainty == usefulnessNever
				allAlways = allAlways && certainty == usefulnessAlways
			}

			if allNever {
				return usefulnessNever
			}

			if allAlways {
				return usefulnessAlways
			}

			return usefulnessSometimes
		}

		collectIntersectionTypeCertainty := func(
			t *checker.Type,
			collectSubTypeCertainty func(t *checker.Type) usefulness,
		) usefulness {
			if utils.Some(utils.IntersectionTypeParts(t), func(t *checker.Type) bool { return collectSubTypeCertainty(t) == usefulnessAlways }) {
				return usefulnessAlways
			}

			return usefulnessNever
		}

		collectTupleCertainty := func(t *checker.Type) usefulness {
			typeArgs := checker.Checker_getTypeArguments(ctx.TypeChecker, t)
			hasNever, hasSometimes := false, false
			for _, typeArg := range typeArgs {
				certainty := collectToStringCertainty(typeArg)
				hasNever = hasNever || certainty == usefulnessNever
				hasSometimes = hasSometimes || certainty == usefulnessSometimes
			}

			if hasNever {
				return usefulnessNever
			}

			if hasSometimes {
				return usefulnessSometimes
			}

			return usefulnessAlways
		}

		collectArrayCertainty := func(t *checker.Type) usefulness {
			elemType := utils.GetNumberIndexType(ctx.TypeChecker, t)
			if elemType == nil {
				panic("array should have number index type")
			}
			return collectToStringCertainty(elemType)
		}

		collectJoinCertainty = func(t *checker.Type) usefulness {
			return joinMemo.get(t, func() usefulness {
				if utils.IsUnionType(t) {
					return collectUnionTypeCertainty(t, func(t *checker.Type) usefulness {
						return collectJoinCertainty(t)
					})
				}

				if utils.IsIntersectionType(t) {
					return collectIntersectionTypeCertainty(t, func(t *checker.Type) usefulness {
						return collectJoinCertainty(t)
					})
				}

				if checker.IsTupleType(t) {
					return collectTupleCertainty(t)
				}

				if checker.Checker_isArrayType(ctx.TypeChecker, t) {
					return collectArrayCertainty(t)
				}

				return usefulnessAlways
			})
		}

		collectToStringCertainty = func(t *checker.Type) usefulness {
			return toStringMemo.get(t, func() usefulness {
				if utils.IsTypeParameter(t) {
					constraint := checker.Checker_getBaseConstraintOfType(ctx.TypeChecker, t)
					if constraint != nil {
						return collectToStringCertainty(constraint)
					}
					// unconstrained generic means `unknown`
					if opts.CheckUnknown {
						return usefulnessSometimes
					}
					return usefulnessAlways
				}

				// the Boolean type definition missing toString()
				if utils.IsTypeFlagSet(t, checker.TypeFlagsBooleanLike) {
					return usefulnessAlways
				}

				if isIgnoredGenericDeclaration(t, opts.IgnoredTypeNames) {
					return usefulnessAlways
				}

				if utils.MatchesTypeOrBaseType(ctx.TypeChecker, t, func(t *checker.Type) bool {
					return slices.Contains(opts.IgnoredTypeNames, utils.GetTypeName(ctx.TypeChecker, t))
				}) {
					return usefulnessAlways
				}

				if utils.IsIntersectionType(t) {
					return collectIntersectionTypeCertainty(t, func(t *checker.Type) usefulness {
						return collectToStringCertainty(t)
					})
				}

				if utils.IsUnionType(t) {
					return collectUnionTypeCertainty(t, func(t *checker.Type) usefulness {
						return collectToStringCertainty(t)
					})
				}

				if checker.IsTupleType(t) {
					return collectTupleCertainty(t)
				}

				if checker.Checker_isArrayType(ctx.TypeChecker, t) {
					return collectArrayCertainty(t)
				}

				if utils.Some(checker.Checker_getPropertiesOfType(ctx.TypeChecker, t), func(property *ast.Symbol) bool {
					return property.ValueDeclaration != nil && isSymbolToPrimitiveMethod(property.ValueDeclaration)
				}) {
					return usefulnessAlways
				}

				foundFallbackOnObject := false
				for _, propertyName := range []string{"toString", "toLocaleString", "valueOf"} {
					property := checker.Checker_getPropertyOfType(ctx.TypeChecker, t, propertyName)
					if property == nil {
						continue
					}

					declarations := property.Declarations
					if len(declarations) == 0 {
						continue
					}

					// If any declaration is not from the Object interface, this is
					// user-defined (e.g. overloaded toString/toLocaleString/valueOf).
					// see https://github.com/typescript-eslint/typescript-eslint/issues/8585
					// see https://github.com/typescript-eslint/typescript-eslint/issues/11945
					if utils.Some(declarations, func(declaration *ast.Declaration) bool {
						return !(ast.IsInterfaceDeclaration(declaration.Parent) &&
							declaration.Parent.AsInterfaceDeclaration().Name().Text() == "Object")
					}) {
						return usefulnessAlways
					}

					foundFallbackOnObject = true
				}

				if foundFallbackOnObject {
					return usefulnessNever
				}

				// unknown
				if opts.CheckUnknown && utils.IsTypeFlagSet(t, checker.TypeFlagsUnknown) {
					return usefulnessSometimes
				}
				// e.g. any
				return usefulnessAlways
			})
		}

		isBuiltInStringCall := func(node *ast.CallExpression) bool {
			callee := ast.SkipParentheses(node.Expression)
			if ast.IsIdentifier(callee) && callee.AsIdentifier().Text == "String" && len(node.Arguments.Nodes) > 0 {
				tt := ctx.TypeChecker.GetTypeAtLocation(callee)
				s := utils.IsBuiltinSymbolLike(ctx.Program, ctx.TypeChecker, tt, "String")
				sc := utils.IsBuiltinSymbolLike(ctx.Program, ctx.TypeChecker, tt, "StringConstructor")
				return s || sc
				// TODO(port-scopemanager)
				// const scope = context.sourceCode.getScope(node);
				// // eslint-disable-next-line @typescript-eslint/internal/prefer-ast-types-enum
				// const variable = scope.set.get('String');
				// return !variable?.defs.length;
				// return true
			}
			return false
		}

		return rule.RuleListeners{
			ast.KindBinaryExpression: func(node *ast.Node) {
				expr := node.AsBinaryExpression()
				if expr.OperatorToken.Kind != ast.KindPlusToken && expr.OperatorToken.Kind != ast.KindPlusEqualsToken {
					return
				}
				leftType := ctx.TypeChecker.GetTypeAtLocation(expr.Left)
				rightType := ctx.TypeChecker.GetTypeAtLocation(expr.Right)

				if utils.GetTypeName(ctx.TypeChecker, leftType) == "string" {
					checkExpression(expr.Right, rightType)
				} else if utils.GetTypeName(ctx.TypeChecker, rightType) == "string" && expr.Left.Kind != ast.KindPrivateIdentifier {
					checkExpression(expr.Left, leftType)
				}
			},
			ast.KindCallExpression: func(node *ast.Node) {

				callExpr := node.AsCallExpression()
				if isBuiltInStringCall(callExpr) && callExpr.Arguments.Nodes[0].Kind != ast.KindSpreadElement {
					checkExpression(callExpr.Arguments.Nodes[0], nil)
					return
				}

				callee := ast.SkipParentheses(callExpr.Expression)
				if ast.IsPropertyAccessExpression(callee) && (callee == callExpr.Expression || !ast.IsOptionalChain(callee)) {
					memberExpr := callee.AsPropertyAccessExpression()
					propertyName := memberExpr.Name().Text()
					if propertyName == "join" {
						t := utils.GetConstrainedTypeAtLocation(ctx.TypeChecker, memberExpr.Expression)
						checkExpressionForArrayJoin(memberExpr.Expression, t)
						return
					} else if propertyName == "toLocaleString" || propertyName == "toString" {
						checkExpression(memberExpr.Expression, nil)
						return
					}
				}
			},
			ast.KindTemplateExpression: func(node *ast.Node) {

				if ast.IsTaggedTemplateExpression(node.Parent) {
					return
				}
				for _, span := range node.AsTemplateExpression().TemplateSpans.Nodes {
					checkExpression(span.Expression(), nil)
				}
			},
		}
	},
}
