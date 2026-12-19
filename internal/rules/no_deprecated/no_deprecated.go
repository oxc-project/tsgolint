package no_deprecated

import (
	"slices"
	"strings"

	"github.com/microsoft/TypeScript/tsc/shim/ast"
	"github.com/microsoft/TypeScript/tsc/shim/checker"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

func buildDeprecatedMessage(name string) rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "deprecated",
		Description: "`" + name + "` is deprecated.",
	}
}

func buildDeprecatedWithReasonMessage(name string, reason string) rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "deprecatedWithReason",
		Description: "`" + name + "` is deprecated. " + reason,
	}
}

func formatPropertyNameForReport(name string) string {
	if name == "" {
		return `""`
	}
	return name
}

func isNodeCalleeOfParent(node *ast.Node) bool {
	parent := ast.WalkUpParenthesizedExpressions(node.Parent)
	if parent == nil {
		return false
	}
	switch parent.Kind {
	case ast.KindNewExpression:
		newExpr := parent.AsNewExpression()
		return ast.SkipParentheses(newExpr.Expression) == node
	case ast.KindCallExpression:
		callExpr := parent.AsCallExpression()
		return ast.SkipParentheses(callExpr.Expression) == node
	case ast.KindTaggedTemplateExpression:
		taggedTemplate := parent.AsTaggedTemplateExpression()
		return ast.SkipParentheses(taggedTemplate.Tag) == node
	case ast.KindJsxOpeningElement:
		jsxOpening := parent.AsJsxOpeningElement()
		return jsxOpening.TagName == node
	case ast.KindJsxSelfClosingElement:
		return parent.AsJsxSelfClosingElement().TagName == node
	default:
		return false
	}
}

func getCallLikeNode(node *ast.Node) *ast.Node {
	callee := node

	// Walk up the tree while we're the property of a PropertyAccessExpression
	// This handles cases like a.b.c() where we need to walk from c to a.b.c
	for {
		if callee.Parent == nil {
			break
		}
		if callee.Parent.Kind != ast.KindPropertyAccessExpression {
			break
		}

		// Only move up if this node is the property (name) of the PropertyAccessExpression
		// Not if it's the expression (object) part
		pae := callee.Parent.AsPropertyAccessExpression()
		if pae.Name().AsNode() != callee {
			break
		}

		callee = callee.Parent
	}

	if isNodeCalleeOfParent(callee) {
		return callee
	}
	return nil
}

func getReportedNodeName(node *ast.Node) string {
	if node.Kind == ast.KindSuperKeyword {
		return "super"
	}
	return node.Text()
}

// Mirrors TypeScript's Checker.isPossiblyDiscriminantValue so context-free type lookup
// only runs on expressions that do not depend on their contextual type.
func isPossiblyDiscriminantValue(node *ast.Node) bool {
	if node == nil {
		return false
	}
	switch node.Kind {
	case ast.KindStringLiteral, ast.KindNumericLiteral, ast.KindBigIntLiteral,
		ast.KindNoSubstitutionTemplateLiteral, ast.KindTemplateExpression,
		ast.KindTrueKeyword, ast.KindFalseKeyword, ast.KindNullKeyword,
		ast.KindIdentifier, ast.KindUndefinedKeyword:
		return true
	case ast.KindPropertyAccessExpression, ast.KindParenthesizedExpression:
		return isPossiblyDiscriminantValue(node.Expression())
	default:
		return false
	}
}

var NoDeprecatedRule = rule.Rule{
	Name: "no-deprecated",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		opts := utils.UnmarshalOptions[NoDeprecatedOptions](options, "no-deprecated")

		// Helper to extract deprecation reason from a JSDoc deprecated tag
		getJsDocDeprecationFromNode := func(node *ast.Node) string {
			// Match IsDeprecatedDeclaration's lookup: variable declarations can
			// inherit their @deprecated tag from the containing statement.
			for node != nil && node.Flags&ast.NodeFlagsPossiblyContainsDeprecatedTag == 0 {
				node = node.Parent
			}
			if node == nil {
				return ""
			}

			jsdocs := node.JSDoc(nil)
			for _, jsdoc := range jsdocs {
				tags := jsdoc.AsJSDoc().Tags
				if tags == nil {
					continue
				}
				for _, tag := range tags.Nodes {
					if ast.IsJSDocDeprecatedTag(tag) {
						deprecatedTag := tag.AsJSDocDeprecatedTag()
						if deprecatedTag.Comment != nil && len(deprecatedTag.Comment.Nodes) > 0 {
							var text strings.Builder
							for _, commentNode := range deprecatedTag.Comment.Nodes {
								text.WriteString(commentNode.Text())
							}
							return text.String()
						}
						return ""
					}
				}
			}
			return ""
		}

		type deprecationInfo struct {
			hasTags    bool
			deprecated bool
			reason     string
		}
		type accessorKey struct {
			symbol *ast.Symbol
			kind   ast.Kind
		}

		var getDeclarationsDeprecation func(declarations []*ast.Node) deprecationInfo

		symbolDeprecations := map[*ast.Symbol]deprecationInfo{}
		getSymbolDeprecation := func(symbol *ast.Symbol) deprecationInfo {
			if info, ok := symbolDeprecations[symbol]; ok {
				return info
			}
			symbolDeprecations[symbol] = deprecationInfo{}
			info := getDeclarationsDeprecation(symbol.Declarations())
			symbolDeprecations[symbol] = info
			return info
		}

		accessorDeprecations := map[accessorKey]deprecationInfo{}
		getAccessorDeprecation := func(symbol *ast.Symbol, kind ast.Kind) deprecationInfo {
			key := accessorKey{symbol, kind}
			if info, ok := accessorDeprecations[key]; ok {
				return info
			}
			accessorDeprecations[key] = deprecationInfo{}
			info := getDeclarationsDeprecation(utils.Filter(symbol.Declarations(), func(declaration *ast.Node) bool {
				return declaration.Kind == kind
			}))
			accessorDeprecations[key] = info
			return info
		}

		// getBaseDeprecation ports the tag lookup of TypeScript's findBaseOfDeclaration. It returns
		// false when no base type has a member that declaration can inherit tags from.
		getBaseDeprecation := func(declaration *ast.Node, seen *[]*ast.Symbol) (deprecationInfo, bool) {
			container := declaration.Parent
			if container != nil && ast.IsConstructorDeclaration(container) {
				container = container.Parent
			}
			if container == nil || declaration.Symbol() == nil {
				return deprecationInfo{}, false
			}

			var superTypeNodes []*ast.Node
			if ast.IsInterfaceDeclaration(container) {
				superTypeNodes = ast.GetHeritageElements(container, ast.KindExtendsKeyword)
			} else if ast.IsClassLike(container) {
				if extends := ast.GetClassExtendsHeritageElement(container); extends != nil {
					superTypeNodes = append(superTypeNodes, extends)
				}
				superTypeNodes = append(superTypeNodes, ast.GetImplementsHeritageClauseElements(container)...)
			}

			isStatic := ast.HasStaticModifier(declaration)
			for _, superTypeNode := range superTypeNodes {
				baseType := ctx.TypeChecker.GetTypeAtLocation(superTypeNode)
				// A class's extends type carries the derived `this` type, and resolving its members
				// instantiates the whole base chain again.
				if checker.Type_objectFlags(baseType)&checker.ObjectFlagsReference != 0 {
					baseType = baseType.Target()
				}
				if isStatic && baseType.Symbol() != nil {
					baseType = ctx.TypeChecker.GetTypeOfSymbol(baseType.Symbol())
				}
				property := checker.Checker_getPropertyOfType(ctx.TypeChecker, baseType, declaration.Symbol().Name())
				if property == nil || slices.Contains(*seen, property) {
					continue
				}
				*seen = append(*seen, property)

				if ast.IsAccessor(declaration) {
					if info := getAccessorDeprecation(property, declaration.Kind); info.hasTags {
						return info, true
					}
				} else if len(property.Declarations()) != 1 {
					continue
				}
				return getSymbolDeprecation(property), true
			}
			return deprecationInfo{}, false
		}

		// getDeclarationsDeprecation ports the deprecation lookup of TypeScript's
		// getJsDocTagsOfDeclarations. Declarations without JSDoc tags, or with @inheritDoc, also
		// inherit the tags of the member they override or implement. hasTags reports whether any tag
		// was found, which decides whether accessors fall back to the tags of the whole property.
		getDeclarationsDeprecation = func(declarations []*ast.Node) deprecationInfo {
			own := deprecationInfo{}
			inheritDoc := false
			for _, declaration := range declarations {
				if !own.deprecated && checker.Checker_IsDeprecatedDeclaration(ctx.TypeChecker, declaration) {
					own = deprecationInfo{hasTags: true, deprecated: true, reason: getJsDocDeprecationFromNode(declaration)}
				}
				for _, jsdoc := range declaration.JSDoc(nil) {
					tags := jsdoc.AsJSDoc().Tags
					if tags == nil {
						continue
					}
					for _, tag := range tags.Nodes {
						own.hasTags = true
						if name := tag.TagName().Text(); name == "inheritDoc" || name == "inheritdoc" {
							inheritDoc = true
						}
					}
				}
			}
			if own.hasTags && !inheritDoc {
				return own
			}

			var seen []*ast.Symbol
			var inherited *deprecationInfo
			for _, declaration := range declarations {
				info, found := getBaseDeprecation(declaration, &seen)
				if !found {
					continue
				}
				own.hasTags = own.hasTags || info.hasTags
				if info.deprecated {
					inherited = &info
				}
			}
			if inherited != nil {
				return deprecationInfo{hasTags: true, deprecated: true, reason: inherited.reason}
			}
			return own
		}

		getJsDocDeprecation := func(symbol *ast.Symbol) (bool, string) {
			if symbol == nil {
				return false, ""
			}
			info := getSymbolDeprecation(symbol)
			return info.deprecated, info.reason
		}

		searchForDeprecationInAliasesChain := func(
			symbol *ast.Symbol,
			checkDeprecationsOfAliasedSymbol bool,
		) (bool, string) {
			if symbol == nil {
				return false, ""
			}

			if !utils.IsSymbolFlagSet(symbol, ast.SymbolFlagsAlias) {
				if checkDeprecationsOfAliasedSymbol {
					return getJsDocDeprecation(symbol)
				}
				return false, ""
			}

			targetSymbol := ctx.TypeChecker.GetAliasedSymbol(symbol)

			// A circular alias chain (for example `export { x } from './a'` in a.ts) never reaches nil or
			// targetSymbol, so stop at the first alias that has been visited.
			visited := map[*ast.Symbol]bool{}
			for utils.IsSymbolFlagSet(symbol, ast.SymbolFlagsAlias) && !visited[symbol] {
				visited[symbol] = true

				isDeprecated, reason := getJsDocDeprecation(symbol)
				if isDeprecated {
					return true, reason
				}

				if checker.Checker_getDeclarationOfAliasSymbol(ctx.TypeChecker, symbol) == nil {
					break
				}

				immediateAliasedSymbol := checker.Checker_getImmediateAliasedSymbol(ctx.TypeChecker, symbol)

				if immediateAliasedSymbol == nil {
					break
				}

				symbol = immediateAliasedSymbol
				if checkDeprecationsOfAliasedSymbol && symbol == targetSymbol {
					return getJsDocDeprecation(symbol)
				}
			}

			return false, ""
		}

		// Helper to get deprecation for call-like expressions (function calls, new expressions, etc.)
		getCallLikeDeprecationForSymbol := func(node *ast.Node, symbol *ast.Symbol) (bool, string) {
			if node == nil || node.Parent == nil {
				return false, ""
			}

			tsNode := ast.WalkUpParenthesizedExpressions(node.Parent)
			// Get the resolved signature for the call
			signature := checker.Checker_getResolvedSignature(ctx.TypeChecker, tsNode, nil, 0)
			if signature == nil {
				return false, ""
			}

			signatureDecl := signature.Declaration()
			if signatureDecl != nil {
				if info := getDeclarationsDeprecation([]*ast.Node{signatureDecl}); info.deprecated {
					return true, info.reason
				}
			}

			if symbol == nil {
				return false, ""
			}

			aliasedSymbol := symbol
			if utils.IsSymbolFlagSet(symbol, ast.SymbolFlagsAlias) {
				aliasedSymbol = ctx.TypeChecker.GetAliasedSymbol(symbol)
			}

			// For property-like signatures, check the symbol itself first
			var symbolDeclarationKind ast.Kind
			if aliasedSymbol != nil && len(aliasedSymbol.Declarations()) > 0 {
				symbolDeclarationKind = aliasedSymbol.Declarations()[0].Kind
			}

			// Properties with function-like types have @deprecated on their symbols, not signatures
			if symbolDeclarationKind != ast.KindMethodDeclaration &&
				symbolDeclarationKind != ast.KindFunctionDeclaration &&
				symbolDeclarationKind != ast.KindMethodSignature {
				isDeprecated, reason := searchForDeprecationInAliasesChain(symbol, true)
				if isDeprecated {
					return true, reason
				}
			} else {
				// For function/method declarations, don't check the aliased symbol
				// but rely on the signature deprecation (checked above)
				isDeprecated, reason := searchForDeprecationInAliasesChain(symbol, false)
				if isDeprecated {
					return true, reason
				}
				if signatureDecl == nil {
					isDeprecated, reason = getJsDocDeprecation(aliasedSymbol)
					if isDeprecated {
						return true, reason
					}
				}
			}

			return false, ""
		}

		getPropertyDeprecation := func(constituents []*checker.Type, propertyName string) (*checker.Type, *ast.Symbol, bool, string) {
			for _, constituent := range constituents {
				property := checker.Checker_getPropertyOfType(ctx.TypeChecker, constituent, propertyName)
				if isDeprecated, reason := searchForDeprecationInAliasesChain(property, true); isDeprecated {
					return constituent, property, true, reason
				}
			}
			return nil, nil, false, ""
		}

		// Helper to get deprecation for JSX attributes
		getJSXAttributeDeprecation := func(elementNode *ast.Node, propertyName string) (bool, string) {
			if elementNode == nil {
				return false, ""
			}

			var tagName *ast.Node
			// Handle both JsxSelfClosingElement and JsxOpeningElement
			switch elementNode.Kind {
			case ast.KindJsxSelfClosingElement:
				tagName = elementNode.AsJsxSelfClosingElement().TagName
			case ast.KindJsxOpeningElement:
				tagName = elementNode.AsJsxOpeningElement().TagName
			}

			if tagName == nil {
				return false, ""
			}

			// Get the contextual type for the JSX element
			contextualType := checker.Checker_getContextualType(ctx.TypeChecker, tagName, 0)
			if contextualType == nil {
				return false, ""
			}

			_, _, isDeprecated, reason := getPropertyDeprecation(utils.UnionTypeParts(contextualType), propertyName)
			return isDeprecated, reason
		}

		getObjectLiteralPropertyName := func(name *ast.Node) (string, bool) {
			if name == nil {
				return "", false
			}

			if ast.IsComputedPropertyName(name) {
				name = name.AsComputedPropertyName().Expression
				if name == nil {
					return "", false
				}

				switch name.Kind {
				case ast.KindStringLiteral, ast.KindNumericLiteral, ast.KindBigIntLiteral:
					return name.Text(), true
				}

				t := ctx.TypeChecker.GetTypeAtLocation(name)
				if t != nil {
					if t.IsStringLiteral() || t.IsNumberLiteral() || t.IsBigIntLiteral() {
						literalType := t.AsLiteralType()
						if value := literalType.Value(); value != nil {
							if str, ok := value.(string); ok {
								return str, true
							}
							return literalType.String(), true
						}
					}
				}

				return "", false
			}

			switch name.Kind {
			case ast.KindIdentifier, ast.KindPrivateIdentifier, ast.KindStringLiteral, ast.KindNumericLiteral, ast.KindBigIntLiteral:
			default:
				return "", false
			}

			return name.Text(), true
		}

		type contextualConstituentsKey struct {
			objectLiteral  *ast.Node
			contextualType *checker.Type
		}
		contextualConstituents := map[contextualConstituentsKey][]*checker.Type{}

		isDiscriminantProperty := func(unionType *checker.Type, propName string) bool {
			unionProp := checker.Checker_getPropertyOfType(ctx.TypeChecker, unionType, propName)
			if unionProp == nil ||
				unionProp.CheckFlags&ast.CheckFlagsSyntheticProperty == 0 ||
				unionProp.CheckFlags&ast.CheckFlagsNonUniformAndLiteral != ast.CheckFlagsNonUniformAndLiteral {
				return false
			}
			unionPropType := checker.Checker_getTypeOfSymbol(ctx.TypeChecker, unionProp)
			return unionPropType == nil || !slices.ContainsFunc(utils.UnionTypeParts(unionPropType), func(t *checker.Type) bool {
				return utils.IsTypeFlagSet(t, checker.TypeFlagsInstantiable)
			})
		}

		typesCanOverlap := func(source *checker.Type, target *checker.Type) bool {
			if utils.IsTypeFlagSet(source, checker.TypeFlagsNever) || utils.IsTypeFlagSet(target, checker.TypeFlagsNever) {
				return false
			}
			return checker.Checker_isTypeAssignableTo(ctx.TypeChecker, source, target) ||
				checker.Checker_isTypeAssignableTo(ctx.TypeChecker, target, source)
		}

		// Mirrors TypeScript's discriminateTypeByDiscriminableItems over object literal properties
		// (including spreads) so non-deprecated discriminated union arms don't pick up sibling arms,
		// while ambiguous or non-discriminated unions keep all compatible constituents.
		getContextualConstituents := func(objectLiteral *ast.Node, contextualType *checker.Type, constituents []*checker.Type) []*checker.Type {
			key := contextualConstituentsKey{objectLiteral: objectLiteral, contextualType: contextualType}
			if cached, ok := contextualConstituents[key]; ok {
				return cached
			}

			objectType := ctx.TypeChecker.GetTypeAtLocation(objectLiteral)
			if objectType == nil {
				contextualConstituents[key] = constituents
				return constituents
			}
			nonPrimitiveUnion := checker.Checker_getUnionTypeEx(ctx.TypeChecker, constituents, checker.UnionReductionNone, nil, nil)
			if nonPrimitiveUnion == nil {
				contextualConstituents[key] = constituents
				return constituents
			}

			var typeMayHaveProperty func(t *checker.Type, propName string) bool
			typeMayHaveProperty = func(t *checker.Type, propName string) bool {
				if t == nil {
					return true
				}
				return slices.ContainsFunc(utils.UnionTypeParts(t), func(part *checker.Type) bool {
					if utils.IsTypeFlagSet(part, checker.TypeFlagsAny|checker.TypeFlagsUnknown|checker.TypeFlagsInstantiable) ||
						checker.Checker_isGenericMappedType(ctx.TypeChecker, part) {
						return true
					}
					if utils.IsTypeFlagSet(part, checker.TypeFlagsIntersection) {
						return slices.ContainsFunc(utils.IntersectionTypeParts(part), func(interPart *checker.Type) bool {
							return typeMayHaveProperty(interPart, propName)
						})
					}
					return checker.Checker_getPropertyOfType(ctx.TypeChecker, part, propName) != nil ||
						checker.Checker_getApplicableIndexInfoForName(ctx.TypeChecker, part, propName) != nil
				})
			}

			props := objectLiteral.Properties()
			hasDynamicComputedKey := slices.ContainsFunc(props, func(p *ast.Node) bool {
				if ast.IsSpreadAssignment(p) {
					return false
				}
				_, ok := getObjectLiteralPropertyName(p.Name())
				return !ok
			})
			propertyMayBeOverwrittenAfter := func(startIdx int, propName string) bool {
				for _, p := range props[startIdx:] {
					if ast.IsSpreadAssignment(p) {
						if typeMayHaveProperty(ctx.TypeChecker.GetTypeAtLocation(p.Expression()), propName) {
							return true
						}
						continue
					}
					pName, ok := getObjectLiteralPropertyName(p.Name())
					if !ok || pName == propName {
						return true
					}
				}
				return false
			}

			remaining := constituents
			for _, objProp := range checker.Checker_getPropertiesOfType(ctx.TypeChecker, objectType) {
				if !isDiscriminantProperty(nonPrimitiveUnion, objProp.Name) {
					continue
				}

				var propType *checker.Type
				decl := objProp.ValueDeclaration
				if decl != nil && decl.Parent == objectLiteral {
					declIdx := slices.Index(props, decl)
					if declIdx < 0 || propertyMayBeOverwrittenAfter(declIdx+1, objProp.Name) {
						continue
					}
					if ast.IsPropertyAssignment(decl) && isPossiblyDiscriminantValue(decl.Initializer()) {
						propType = checker.Checker_getContextFreeTypeOfExpression(ctx.TypeChecker, decl.Initializer())
					}
				} else {
					lastSpreadSourceIdx := -1
					for i := len(props) - 1; i >= 0; i-- {
						if ast.IsSpreadAssignment(props[i]) && typeMayHaveProperty(ctx.TypeChecker.GetTypeAtLocation(props[i].Expression()), objProp.Name) {
							lastSpreadSourceIdx = i
							break
						}
					}
					if lastSpreadSourceIdx >= 0 && propertyMayBeOverwrittenAfter(lastSpreadSourceIdx+1, objProp.Name) {
						continue
					}
				}
				if propType == nil {
					propType = checker.Checker_getTypeOfSymbol(ctx.TypeChecker, objProp)
				}
				if propType == nil {
					continue
				}

				sourceParts := utils.UnionTypeParts(propType)
				var matching []*checker.Type
				matchedAny := false
				for _, constituent := range remaining {
					targetType := checker.Checker_getTypeOfPropertyOrIndexSignatureOfType(ctx.TypeChecker, constituent, objProp.Name)
					if targetType == nil {
						matching = append(matching, constituent)
						continue
					}
					targetParts := utils.UnionTypeParts(targetType)
					if slices.ContainsFunc(sourceParts, func(part *checker.Type) bool {
						return slices.ContainsFunc(targetParts, func(targetPart *checker.Type) bool {
							return typesCanOverlap(part, targetPart)
						})
					}) {
						matchedAny = true
						matching = append(matching, constituent)
					}
				}
				if matchedAny && len(matching) > 0 {
					remaining = matching
					if len(remaining) == 1 {
						contextualConstituents[key] = remaining
						return remaining
					}
				}
			}

			if !hasDynamicComputedKey && utils.IsStrictCompilerOptionEnabled(ctx.Program.Options(), ctx.Program.Options().StrictNullChecks) && len(remaining) > 1 {
				for _, unionProp := range checker.Checker_getPropertiesOfType(ctx.TypeChecker, nonPrimitiveUnion) {
					if unionProp.Flags&ast.SymbolFlagsOptional == 0 ||
						typeMayHaveProperty(objectType, unionProp.Name) ||
						!isDiscriminantProperty(nonPrimitiveUnion, unionProp.Name) {
						continue
					}
					var matching []*checker.Type
					matchedAny := false
					for _, constituent := range remaining {
						prop := checker.Checker_getPropertyOfType(ctx.TypeChecker, constituent, unionProp.Name)
						if prop == nil {
							matching = append(matching, constituent)
							continue
						}
						if prop.Flags&ast.SymbolFlagsOptional != 0 {
							matchedAny = true
							matching = append(matching, constituent)
							continue
						}
						propType := checker.Checker_getTypeOfSymbol(ctx.TypeChecker, prop)
						if propType != nil && slices.ContainsFunc(utils.UnionTypeParts(propType), func(t *checker.Type) bool {
							return utils.IsTypeFlagSet(t, checker.TypeFlagsUndefined|checker.TypeFlagsAny|checker.TypeFlagsUnknown|checker.TypeFlagsVoid)
						}) {
							matchedAny = true
							matching = append(matching, constituent)
						}
					}
					if matchedAny && len(matching) > 0 {
						remaining = matching
						if len(remaining) == 1 {
							contextualConstituents[key] = remaining
							return remaining
						}
					}
				}
			}

			contextualConstituents[key] = remaining
			return remaining
		}

		getContextualObjectLiteralPropertyDeprecation := func(propertyNode *ast.Node, name *ast.Node) (string, *checker.Type, *ast.Symbol, bool, string) {
			if propertyNode == nil || propertyNode.Parent == nil || !ast.IsObjectLiteralExpression(propertyNode.Parent) {
				return "", nil, nil, false, ""
			}

			propertyName, ok := getObjectLiteralPropertyName(name)
			if !ok {
				return "", nil, nil, false, ""
			}

			contextualType := checker.Checker_getContextualType(ctx.TypeChecker, propertyNode.Parent, checker.ContextFlagsNone)
			if contextualType == nil {
				return "", nil, nil, false, ""
			}

			// An object literal can't satisfy a primitive constituent, whose apparent type can have
			// unrelated deprecated members such as `String#link`.
			constituents := utils.Filter(utils.UnionTypeParts(contextualType), func(t *checker.Type) bool {
				return !utils.IsTypeFlagSet(t, checker.TypeFlagsPrimitive)
			})
			constituent, property, isDeprecated, reason := getPropertyDeprecation(constituents, propertyName)
			if !isDeprecated {
				return propertyName, nil, nil, false, ""
			}
			if len(constituents) > 1 {
				narrowed := getContextualConstituents(propertyNode.Parent, contextualType, constituents)
				constituent, property, isDeprecated, reason = getPropertyDeprecation(narrowed, propertyName)
				if !isDeprecated {
					return propertyName, nil, nil, false, ""
				}
			}
			return propertyName, constituent, property, true, reason
		}

		checkObjectLiteralPropertyDeprecation := func(propertyNode *ast.Node, name *ast.Node) {
			propertyName, contextualType, property, isDeprecated, reason := getContextualObjectLiteralPropertyDeprecation(propertyNode, name)
			if !isDeprecated {
				return
			}

			if len(opts.Allow) > 0 {
				nameType := ctx.TypeChecker.GetTypeAtLocation(name)
				propertyNameAllowed := slices.ContainsFunc(opts.Allow, func(specifier utils.TypeOrValueSpecifier) bool {
					return utils.SymbolMatchesSpecifierNameAndSource(property, propertyName, specifier, ctx.Program)
				})
				if utils.TypeMatchesSomeSpecifier(contextualType, opts.Allow, ctx.Program) ||
					utils.TypeMatchesSomeSpecifier(nameType, opts.Allow, ctx.Program) ||
					propertyNameAllowed {
					return
				}
			}

			reportedPropertyName := formatPropertyNameForReport(propertyName)
			if reason == "" {
				ctx.ReportNode(name, buildDeprecatedMessage(reportedPropertyName))
			} else {
				ctx.ReportNode(name, buildDeprecatedWithReasonMessage(reportedPropertyName, strings.TrimSpace(reason)))
			}
		}

		// Helper to get the source type for a binding pattern by walking up the tree
		// This is declared as a variable to allow recursive calls
		var getBindingPatternSourceType func(bindingPattern *ast.Node) *checker.Type
		getBindingPatternSourceType = func(bindingPattern *ast.Node) *checker.Type {
			current := bindingPattern

			for current != nil {
				switch current.Kind {
				case ast.KindVariableDeclaration:
					varDecl := current.AsVariableDeclaration()
					if varDecl.Initializer != nil {
						return ctx.TypeChecker.GetTypeAtLocation(varDecl.Initializer)
					}
					return nil

				case ast.KindParameter:
					return ctx.TypeChecker.GetTypeAtLocation(current)

				case ast.KindBindingElement:
					// For nested destructuring like { bar: { anchor } }
					// We need to get the type of the parent property
					bindingElem := current.AsBindingElement()

					// Get the parent binding pattern
					if current.Parent != nil {
						parentPattern := current.Parent

						// Get the source type of the parent pattern
						parentSourceType := getBindingPatternSourceType(parentPattern)
						if parentSourceType == nil {
							return nil
						}

						// Get the property name for this binding element
						propertyName := ""
						if bindingElem.PropertyName != nil {
							if bindingElem.PropertyName.Kind == ast.KindComputedPropertyName {
								return nil
							}
							propertyName = bindingElem.PropertyName.Text()
						} else if bindingElem.Name() != nil {
							name := bindingElem.Name()
							// The name might be a binding pattern for nested destructuring
							// For example: const [{ anchor }] = x where x is a tuple
							if name.Kind == ast.KindObjectBindingPattern || name.Kind == ast.KindArrayBindingPattern {
								// Special case: when destructuring from an array/tuple
								// e.g., const [{ anchor }] = x where x: [item: Props]
								// We can't get a property name, so we need to use the type checker differently
								// Return nil for now - the caller will need to use TypeChecker.GetTypeAtLocation
								return nil
							} else {
								propertyName = name.Text()
							}
						}

						if propertyName == "" {
							return nil
						}

						// Get the type of this property
						property := checker.Checker_getPropertyOfType(ctx.TypeChecker, parentSourceType, propertyName)
						if property != nil {
							return ctx.TypeChecker.GetTypeOfSymbolAtLocation(property, current)
						}
					}
					return nil

				case ast.KindArrayBindingPattern:
					// For array destructuring, get the source type
					parentSourceType := getBindingPatternSourceType(current.Parent)
					if parentSourceType == nil {
						return nil
					}
					// For arrays/tuples, try to get the first element type (index 0)
					// Try getting property "0" for tuple types
					property := checker.Checker_getPropertyOfType(ctx.TypeChecker, parentSourceType, "0")
					if property != nil {
						return ctx.TypeChecker.GetTypeOfSymbolAtLocation(property, current)
					}
					return parentSourceType

				case ast.KindObjectBindingPattern:
					// Continue walking up
					current = current.Parent
					continue
				}

				current = current.Parent
			}

			return nil
		}

		// Extract the deprecation reason from JSDoc comments
		getDeprecationReason := func(node *ast.Node) (bool, string) {
			callLikeNode := getCallLikeNode(node)
			if callLikeNode != nil {
				return getCallLikeDeprecationForSymbol(callLikeNode, ctx.TypeChecker.GetSymbolAtLocation(callLikeNode))
			}

			if node.Parent != nil && node.Parent.Kind == ast.KindJsxAttribute && node.Kind != ast.KindSuperKeyword {
				// node.Parent is JsxAttribute, node.Parent.Parent is JsxAttributes, node.Parent.Parent.Parent is the element
				if node.Parent.Parent != nil && node.Parent.Parent.Parent != nil {
					return getJSXAttributeDeprecation(node.Parent.Parent.Parent, node.Text())
				}
			}

			// Handle object binding patterns (destructuring) and shorthand properties
			if node.Parent != nil && node.Kind != ast.KindSuperKeyword {
				parent := node.Parent

				// Handle shorthand BindingElement in object destructuring: const { b } = a.
				// Renamed property keys resolve to the destructured property via
				// GetSymbolAtLocation below, while array/renamed/rest binding names are
				// filtered out by isDeclaration above.
				if parent.Kind == ast.KindBindingElement && parent.Parent != nil && parent.AsBindingElement().Name() == node {
					bindingPattern := parent.Parent
					sourceType := getBindingPatternSourceType(bindingPattern)

					// If getBindingPatternSourceType returns nil (e.g., for nested destructuring),
					// try using TypeChecker.GetTypeAtLocation as a fallback
					if sourceType == nil {
						sourceType = ctx.TypeChecker.GetTypeAtLocation(bindingPattern)
					}

					_, _, isDeprecated, reason := getPropertyDeprecation(utils.UnionTypeParts(sourceType), node.Text())
					return isDeprecated, reason
				}

				// Handle shorthand property assignments in object literals
				if parent.Kind == ast.KindShorthandPropertyAssignment && parent.Parent != nil {
					parentType := ctx.TypeChecker.GetTypeAtLocation(parent.Parent)
					if parentType != nil {
						propertySymbol := ctx.TypeChecker.GetSymbolAtLocation(node)
						property := checker.Checker_getPropertyOfType(ctx.TypeChecker, parentType, node.Text())

						// Check alias chain first
						isDeprecated, reason := searchForDeprecationInAliasesChain(propertySymbol, true)
						if isDeprecated {
							return true, reason
						}

						// Check the property on the type
						isDeprecated, reason = getJsDocDeprecation(property)
						if isDeprecated {
							return true, reason
						}

						// Check the property symbol itself
						isDeprecated, reason = getJsDocDeprecation(propertySymbol)
						if isDeprecated {
							return true, reason
						}

						// Check shorthand assignment value symbol
						if propertySymbol != nil && propertySymbol.ValueDeclaration() != nil {
							valueSymbol := checker.Checker_GetShorthandAssignmentValueSymbol(ctx.TypeChecker, propertySymbol.ValueDeclaration())
							isDeprecated, reason = searchForDeprecationInAliasesChain(valueSymbol, true)
							if isDeprecated {
								return true, reason
							}
						}
					}
				}
			}

			return searchForDeprecationInAliasesChain(
				ctx.TypeChecker.GetSymbolAtLocation(node),
				true,
			)
		}

		// Check if a node is a declaration (should not report on declarations)
		// TODO: TypeScript implementation handles more complex cases like:
		// - ArrayPattern elements
		// - ClassExpression
		// - TSEnumMember
		// - MethodDefinition/PropertyDefinition/AccessorProperty key checks
		// - Property shorthand and value checks with ObjectPattern
		// - AssignmentPattern left side
		// - More function-like and type declaration kinds
		// We handle the most common cases but may miss some edge cases.
		isDeclaration := func(node *ast.Node) bool {
			parent := node.Parent
			if parent == nil {
				return false
			}

			switch parent.Kind {
			case ast.KindBindingElement:
				bindingElem := parent.AsBindingElement()
				// Array binding elements only declare locals, and renamed or rest object
				// binding elements declare locals on their Name(). Shorthand object binding
				// elements also represent property reads, so they are handled separately.
				return parent.Parent != nil &&
					bindingElem.Name() == node &&
					(parent.Parent.Kind == ast.KindArrayBindingPattern ||
						bindingElem.PropertyName != nil ||
						bindingElem.DotDotDotToken != nil)
			case ast.KindClassExpression:
				fallthrough
			case ast.KindVariableDeclaration:
				fallthrough
			case ast.KindEnumMember:
				fallthrough
			case ast.KindClassDeclaration:
				return parent.Name() == node

			case ast.KindMethodDeclaration:
				fallthrough
			case ast.KindPropertyDeclaration:
				fallthrough
			case ast.KindGetAccessor:
				fallthrough
			case ast.KindSetAccessor:
				return parent.Name() == node

			case ast.KindPropertyAssignment:
				// Property keys in object literals are declarations
				// But property values are uses (not declarations)
				propAssign := parent.AsPropertyAssignment()
				// Check if node is the value (initializer)
				if propAssign.Initializer == node {
					// This is the value side (e.g., test in { prop: test })
					return false
				}
				// This is the key side - it's a declaration if parent is ObjectLiteralExpression
				return parent.Parent != nil && parent.Parent.Kind == ast.KindObjectLiteralExpression

			case ast.KindFunctionDeclaration:
				fallthrough
			case ast.KindFunctionExpression:
				fallthrough
			case ast.KindEnumDeclaration:
				fallthrough
			case ast.KindInterfaceDeclaration:
				fallthrough
			case ast.KindModuleDeclaration:
				fallthrough
			case ast.KindMethodSignature:
				fallthrough
			case ast.KindPropertySignature:
				fallthrough
			case ast.KindTypeAliasDeclaration:
				fallthrough
			case ast.KindTypeParameter:
				return true
			case ast.KindParameter:
				fallthrough
			case ast.KindImportEqualsDeclaration:
				return parent.Name() == node
			default:
				return false
			}
		}

		// Check if we're inside an import statement
		// TODO: TypeScript implementation checks more boundary node types:
		// - ArrowFunctionExpression
		// - ExportAllDeclaration
		// - ExportNamedDeclaration
		// - TSInterfaceDeclaration
		// - FunctionExpression
		// - Program
		// - TSUnionType
		// - VariableDeclarator
		// We check the most common boundaries but may not catch all cases.
		isInsideImport := func(node *ast.Node) bool {
			current := node
			for current != nil {
				kind := current.Kind
				if kind == ast.KindImportDeclaration {
					return true
				}
				// Stop at certain boundaries
				if kind == ast.KindSourceFile ||
					kind == ast.KindBlock ||
					kind == ast.KindFunctionDeclaration ||
					kind == ast.KindClassDeclaration {
					return false
				}
				current = current.Parent
			}
			return false
		}

		checkIdentifier := func(node *ast.Node) {
			if isDeclaration(node) || isInsideImport(node) {
				return
			}

			isDeprecated, deprecationReason := getDeprecationReason(node)

			if !isDeprecated {
				return
			}

			if len(opts.Allow) > 0 {
				ty := ctx.TypeChecker.GetTypeAtLocation(node)

				// TODO: if type OR value is allowed, skip

				if utils.TypeMatchesSomeSpecifier(ty, opts.Allow, ctx.Program) ||
					utils.ValueMatchesSomeSpecifier(node, opts.Allow, ctx.Program, ctx.TypeChecker) {
					return
				}
			}

			name := getReportedNodeName(node)
			if deprecationReason == "" {
				ctx.ReportNode(node, buildDeprecatedMessage(name))
			} else {
				ctx.ReportNode(node, buildDeprecatedWithReasonMessage(name, strings.TrimSpace(deprecationReason)))
			}
		}

		// Check element access expressions with literal keys (e.g., a['b'])
		checkElementAccessExpression := func(node *ast.Node) {
			eae := node.AsElementAccessExpression()
			if eae.ArgumentExpression == nil {
				return
			}

			// Get the type of the property being accessed
			propertyType := ctx.TypeChecker.GetTypeAtLocation(eae.ArgumentExpression)
			if propertyType == nil {
				return
			}

			// Only check if the property is a literal type (string or number literal)
			isStringLit := propertyType.IsStringLiteral()
			isNumberLit := utils.IsTypeFlagSet(propertyType, checker.TypeFlagsNumberLiteral)
			isBigIntLit := utils.IsTypeFlagSet(propertyType, checker.TypeFlagsBigIntLiteral)

			if !isStringLit && !isNumberLit && !isBigIntLit {
				return
			}

			objectType := ctx.TypeChecker.GetTypeAtLocation(eae.Expression)

			// Get the property name from the literal type
			literalType := propertyType.AsLiteralType()
			if literalType == nil {
				return
			}

			var propertyName string
			value := literalType.Value()
			if value == nil {
				return
			}

			// Convert value to string
			if str, ok := value.(string); ok {
				propertyName = str
			} else {
				// For numbers or other types, use String() representation
				propertyName = literalType.String()
			}

			constituents := utils.UnionTypeParts(objectType)
			var (
				constituent  *checker.Type
				property     *ast.Symbol
				isDeprecated bool
				reason       string
			)
			if isNodeCalleeOfParent(node) {
				foundProperty := false
				for _, c := range constituents {
					prop := checker.Checker_getPropertyOfType(ctx.TypeChecker, c, propertyName)
					if prop == nil {
						continue
					}
					foundProperty = true
					if dep, r := getCallLikeDeprecationForSymbol(node, prop); dep {
						constituent, property, isDeprecated, reason = c, prop, true, r
						break
					}
				}
				if !foundProperty {
					isDeprecated, reason = getCallLikeDeprecationForSymbol(node, nil)
				}
			} else {
				constituent, property, isDeprecated, reason = getPropertyDeprecation(constituents, propertyName)
			}
			if !isDeprecated {
				return
			}

			if len(opts.Allow) > 0 {
				accessType := ctx.TypeChecker.GetTypeAtLocation(node)
				propertySymbol := property
				if propertySymbol != nil && utils.IsSymbolFlagSet(propertySymbol, ast.SymbolFlagsAlias) {
					propertySymbol = ctx.TypeChecker.GetAliasedSymbol(propertySymbol)
				}
				propertyAllowed := slices.ContainsFunc(opts.Allow, func(specifier utils.TypeOrValueSpecifier) bool {
					if propertySymbol != nil {
						return utils.SymbolMatchesSpecifierNameAndSource(propertySymbol, propertyName, specifier, ctx.Program)
					}
					return specifier.From == utils.TypeOrValueSpecifierFromName && slices.Contains(specifier.Name, propertyName)
				})
				if (constituent != nil && utils.TypeMatchesSomeSpecifier(constituent, opts.Allow, ctx.Program)) ||
					utils.TypeMatchesSomeSpecifier(accessType, opts.Allow, ctx.Program) ||
					propertyAllowed {
					return
				}
			}

			// Report on the argument expression (the key being accessed)
			if reason == "" {
				ctx.ReportNode(eae.ArgumentExpression, buildDeprecatedMessage(propertyName))
			} else {
				ctx.ReportNode(eae.ArgumentExpression, buildDeprecatedWithReasonMessage(propertyName, strings.TrimSpace(reason)))
			}
		}

		return rule.RuleListeners{
			ast.KindIdentifier: func(node *ast.Node) {
				if node.Parent == nil {
					return
				}

				// Skip JSX closing elements to avoid duplicate reports
				if node.Parent.Kind == ast.KindJsxClosingElement {
					return
				}

				// Skip identifiers directly in export declarations (not in specifiers)
				if node.Parent.Kind == ast.KindExportDeclaration {
					return
				}

				// Skip namespace exports like: export * as ns from 'module'
				// The identifier 'ns' is the export name, not a usage
				if node.Parent.Kind == ast.KindNamespaceExport {
					return
				}

				if parent := ast.WalkUpParenthesizedExpressions(node.Parent); ast.IsElementAccessExpression(parent) &&
					ast.SkipParentheses(parent.AsElementAccessExpression().ArgumentExpression) == node {
					return
				}

				// Handle export specifiers: export { foo } or export { foo as bar }
				if node.Parent.Kind == ast.KindExportSpecifier {
					exportSpec := node.Parent.AsExportSpecifier()

					// In "export { foo as bar }":
					//   - PropertyName points to "foo" (the local symbol being exported)
					//   - Name() returns "bar" (the exported name)
					// In "export { foo }":
					//   - PropertyName is nil
					//   - Name() returns "foo"

					// Check which identifier we're looking at
					isPropertyName := exportSpec.PropertyName != nil && exportSpec.PropertyName.AsNode() == node

					if isPropertyName {
						// This is the local binding (foo in "export { foo as bar }")
						// We should NOT report on the local name, only on the export
						return
					}

					// This is the exported identifier (the alias)
					// Check if the export specifier itself has a @deprecated tag
					// If so, we should NOT report (the re-export is explicitly marked as deprecated)
					jsdocs := node.Parent.JSDoc(nil)
					hasDeprecatedTag := false
					for _, jsdoc := range jsdocs {
						tags := jsdoc.AsJSDoc().Tags
						if tags == nil {
							continue
						}
						if slices.ContainsFunc(tags.Nodes, ast.IsJSDocDeprecatedTag) {
							hasDeprecatedTag = true
						}
						if hasDeprecatedTag {
							break
						}
					}

					if hasDeprecatedTag {
						// The export specifier itself is marked deprecated
						// Don't report - this is intentional documentation of the deprecation
						return
					}

					// Fall through to check if the underlying symbol is deprecated
				}

				checkIdentifier(node)
			},

			// TODO: TypeScript implementation listens to MemberExpression for computed property access.
			// We have checkElementAccessExpression registered to handle element access with literal keys.
			// This handles cases like obj['deprecatedProp'] where the key is a literal.
			ast.KindElementAccessExpression: checkElementAccessExpression,
			ast.KindPropertyAssignment: func(node *ast.Node) {
				checkObjectLiteralPropertyDeprecation(node, node.Name())
			},
			ast.KindShorthandPropertyAssignment: func(node *ast.Node) {
				checkObjectLiteralPropertyDeprecation(node, node.Name())
			},
			ast.KindMethodDeclaration: func(node *ast.Node) {
				checkObjectLiteralPropertyDeprecation(node, node.Name())
			},
			ast.KindGetAccessor: func(node *ast.Node) {
				checkObjectLiteralPropertyDeprecation(node, node.Name())
			},
			ast.KindSetAccessor: func(node *ast.Node) {
				checkObjectLiteralPropertyDeprecation(node, node.Name())
			},
			ast.KindPrivateIdentifier: checkIdentifier,
			ast.KindSuperKeyword:      checkIdentifier,
		}
	},
}
