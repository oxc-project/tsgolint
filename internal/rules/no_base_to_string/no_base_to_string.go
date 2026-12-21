package no_base_to_string

import (
	"fmt"
	"slices"
	"sort"

	"github.com/microsoft/TypeScript/tsc/shim/ast"
	"github.com/microsoft/TypeScript/tsc/shim/checker"
	"github.com/microsoft/TypeScript/tsc/shim/scanner"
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

type certaintyFrame struct {
	// cycleDepth is the shallowest depth of a type being computed that this
	// one's certainty relied on.
	cycleDepth int
	// pendingStart is the length of certaintyMemo.pending when this type started.
	pendingStart int
}

type pendingCertainty struct {
	t         *checker.Type
	certainty usefulness
}

// certaintyMemo holds the certainty of each type, shared by every check in a
// file.
//
// A type that is reached again while it is being computed is first treated as
// always useful, so recursive types terminate. A certainty that relied on an
// enclosing type that is still being computed depends on how the type was
// reached, so it is not cached in values. Recomputing it on every path takes
// time exponential in the size of the cycle, so it stays in pending until the
// outermost type of its cycle finishes. That type is then recomputed, with each
// type that was reached again treated as the certainty it had on the last pass,
// until none of them changes. Every type of the cycle then has the certainty
// that a check starting at that type computes.
//
// That doesn't hold for a cycle through an intersection, where what a check
// computes also depends on which checks ran before it. When an intersection is
// in a cycle, the whole check starts over as unshared and recomputes on every
// path, including any other cycle it reaches. Certainties already in values
// stay.
//
// The loop ends because outside an intersection a certainty only moves from
// always through sometimes to never when a certainty it relied on does, and
// every assumed certainty starts at always. A union, tuple, array or type
// parameter rule that can move a certainty the other way could repeat forever.
type certaintyMemo struct {
	values map[*checker.Type]usefulness
	depths map[*checker.Type]int
	frames []certaintyFrame
	// pending holds finished types whose certainty relied on a type that is
	// still being computed.
	pending        []pendingCertainty
	pendingIndexes map[*checker.Type]int
	// assumed is what each type that was reached again while being computed is
	// treated as.
	assumed  map[*checker.Type]usefulness
	unshared bool
	// abandoned is set when an intersection is in a cycle. Every type being
	// computed then finishes without a certainty.
	abandoned bool
}

func newCertaintyMemo() *certaintyMemo {
	return &certaintyMemo{
		values:         map[*checker.Type]usefulness{},
		depths:         map[*checker.Type]int{},
		pendingIndexes: map[*checker.Type]int{},
		assumed:        map[*checker.Type]usefulness{},
	}
}

// get returns the certainty of t, computing it if needed.
func (m *certaintyMemo) get(t *checker.Type, compute func() usefulness) usefulness {
	for {
		if certainty, ok := m.start(t); ok {
			return certainty
		}
		if certainty, ok := m.finish(t, compute()); ok {
			return certainty
		}
	}
}

// start returns the certainty of t if it is known, or starts computing it.
func (m *certaintyMemo) start(t *checker.Type) (usefulness, bool) {
	if certainty, ok := m.values[t]; ok {
		return certainty, true
	}

	if m.abandoned {
		return usefulnessAlways, true
	}

	if depth, ok := m.depths[t]; ok {
		m.reachCycle(depth)
		if m.unshared {
			return usefulnessAlways, true
		}
		certainty, ok := m.assumed[t]
		if !ok {
			certainty = usefulnessAlways
			m.assumed[t] = certainty
		}
		return certainty, true
	}

	if index, ok := m.pendingIndexes[t]; ok {
		// t relied on a type that was being computed when it finished and still
		// is. The deepest such type is in a cycle with it, and has recorded what
		// t relied on.
		depth := sort.Search(len(m.frames), func(depth int) bool {
			return m.frames[depth].pendingStart > index
		}) - 1
		m.reachCycle(depth)
		return m.pending[index].certainty, true
	}

	depth := len(m.frames)
	m.depths[t] = depth
	m.frames = append(m.frames, certaintyFrame{cycleDepth: depth, pendingStart: len(m.pending)})
	return usefulnessAlways, false
}

// finish returns the certainty of t, or false when t has to be computed again.
func (m *certaintyMemo) finish(t *checker.Type, certainty usefulness) (usefulness, bool) {
	depth := m.depths[t]
	delete(m.depths, t)
	frame := m.frames[depth]
	m.frames = m.frames[:depth]
	reliedOnEnclosing := frame.cycleDepth < depth

	if m.unshared {
		if reliedOnEnclosing {
			m.reachCycle(frame.cycleDepth)
		} else {
			m.values[t] = certainty
		}
		m.unshared = depth > 0
		return certainty, true
	}

	_, wasReached := m.assumed[t]
	inCycle := reliedOnEnclosing || frame.pendingStart < len(m.pending) || wasReached
	if m.abandoned || (inCycle && utils.IsIntersectionType(t)) {
		m.abandoned = depth > 0
		if m.abandoned {
			return usefulnessAlways, true
		}
		m.pending = m.pending[:0]
		clear(m.pendingIndexes)
		clear(m.assumed)
		m.unshared = true
		return usefulnessAlways, false
	}

	if reliedOnEnclosing {
		m.reachCycle(frame.cycleDepth)
		m.pendingIndexes[t] = len(m.pending)
		m.pending = append(m.pending, pendingCertainty{t, certainty})
		return certainty, true
	}

	if !inCycle {
		m.values[t] = certainty
		return certainty, true
	}

	m.pending = append(m.pending, pendingCertainty{t, certainty})
	members := m.pending[frame.pendingStart:]
	changed := false
	for _, member := range members {
		if assumed, ok := m.assumed[member.t]; ok && assumed != member.certainty {
			m.assumed[member.t] = member.certainty
			changed = true
		}
	}
	for _, member := range members {
		delete(m.pendingIndexes, member.t)
		if !changed {
			delete(m.assumed, member.t)
			m.values[member.t] = member.certainty
		}
	}
	m.pending = m.pending[:frame.pendingStart]
	return certainty, !changed
}

func (m *certaintyMemo) reachCycle(depth int) {
	if top := len(m.frames) - 1; top >= 0 {
		m.frames[top].cycleDepth = min(m.frames[top].cycleDepth, depth)
	}
}

func isIgnoredGenericDeclaration(t *checker.Type, ignoredTypeNames []string) bool {
	symbol := checker.Type_symbol(t)
	if alias := checker.Type_alias(t); alias != nil {
		symbol = alias.Symbol()
	}
	if symbol == nil || len(symbol.Declarations()) == 0 || !slices.Contains(ignoredTypeNames, symbol.Name()) {
		return false
	}
	declaration := symbol.Declarations()[0]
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
					return property.ValueDeclaration() != nil && isSymbolToPrimitiveMethod(property.ValueDeclaration())
				}) {
					return usefulnessAlways
				}

				foundFallbackOnObject := false
				for _, propertyName := range []string{"toString", "toLocaleString", "valueOf"} {
					property := checker.Checker_getPropertyOfType(ctx.TypeChecker, t, propertyName)
					if property == nil {
						continue
					}

					declarations := property.Declarations()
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
			if !ast.IsIdentifier(callee) || callee.AsIdentifier().Text != "String" || len(node.Arguments.Nodes) == 0 {
				return false
			}
			symbol := ctx.TypeChecker.GetSymbolAtLocation(callee)
			return symbol == nil || !utils.Some(symbol.Declarations(), func(declaration *ast.Node) bool {
				return ast.GetSourceFileOfNode(declaration) == ctx.SourceFile
			})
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
