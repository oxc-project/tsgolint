package unbound_method

import (
	"github.com/microsoft/TypeScript/tsc/shim/ast"
	"github.com/microsoft/TypeScript/tsc/shim/checker"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

//go:generate node ./generate-natively-bound-members.mjs

const baseMessage = "Avoid referencing unbound methods which may cause unintentional scoping of `this`."

func buildUnboundMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "unbound",
		Description: baseMessage,
	}
}
func buildUnboundWithoutThisAnnotationMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "unboundWithoutThisAnnotation",
		Description: baseMessage,
		Help:        "If your function does not access `this`, you can annotate it with `this: void`, or consider using an arrow function instead.",
	}
}

func buildUnboundDiagnostic(sourceFile *ast.SourceFile, node *ast.Node, dangerousReference *ast.Node, message rule.RuleMessage) rule.RuleDiagnostic {
	diagnosticRange := utils.TrimNodeTextRange(sourceFile, node)
	dangerousRange := utils.TrimNodeTextRange(sourceFile, dangerousReference)
	labeledRanges := []rule.RuleLabeledRange{}

	if diagnosticRange.Pos() != dangerousRange.Pos() || diagnosticRange.End() != dangerousRange.End() {
		labeledRanges = append(labeledRanges, rule.RuleLabeledRange{
			Label: "This reference may be unbound and lose `this` context",
			Range: dangerousRange,
		})
	}

	return rule.RuleDiagnostic{
		Range:         diagnosticRange,
		Message:       message,
		LabeledRanges: labeledRanges,
	}
}

func isNodeInsideTypeDeclaration(node *ast.Node) bool {
	for parent := node.Parent; parent != nil; parent = parent.Parent {
		switch parent.Kind {
		case ast.KindClassDeclaration:
			if utils.IncludesModifier(parent, ast.KindDeclareKeyword) {
				return true
			}
		case ast.KindMethodDeclaration:
			if utils.IncludesModifier(parent, ast.KindAbstractKeyword) {
				return true
			}
		case ast.KindFunctionDeclaration:
			if parent.Body() == nil {
				return true
			}
		case ast.KindFunctionType, ast.KindInterfaceDeclaration, ast.KindTypeAliasDeclaration:
			return true
		case ast.KindVariableStatement:
			if utils.IncludesModifier(parent, ast.KindDeclareKeyword) {
				return true
			}
		}
	}
	return false
}

func isSafeUse(node *ast.Node) bool {
	parent := node
	for {
		node = parent
		parent = parent.Parent
		if parent == nil {
			break
		}
		switch parent.Kind {
		case ast.KindParenthesizedExpression:
			continue
		case ast.KindIfStatement,
			ast.KindForStatement,
			ast.KindPropertyAccessExpression,
			ast.KindElementAccessExpression,
			ast.KindSwitchStatement,
			ast.KindWhileStatement:
			return true
		case ast.KindPostfixUnaryExpression:
			operator := parent.AsPostfixUnaryExpression().Operator
			return operator == ast.KindPlusPlusToken || operator == ast.KindMinusMinusToken
		case ast.KindPrefixUnaryExpression:
			operator := parent.AsPrefixUnaryExpression().Operator
			return operator == ast.KindPlusPlusToken || operator == ast.KindMinusMinusToken || operator == ast.KindExclamationToken
		case ast.KindCallExpression:
			return parent.Expression() == node
		case ast.KindConditionalExpression:
			return parent.AsConditionalExpression().Condition == node
		case ast.KindTaggedTemplateExpression:
			return parent.AsTaggedTemplateExpression().Tag == node
		case ast.KindDeleteExpression, ast.KindTypeOfExpression, ast.KindVoidExpression:
			return true
		case ast.KindBinaryExpression:
			expr := parent.AsBinaryExpression()
			operatorKind := expr.OperatorToken.Kind
			switch operatorKind {
			case ast.KindAmpersandAmpersandToken:
				if expr.Left == node {
					// this is safe, as && will return the left if and only if it"s falsy
					return true
				}
				// in all other cases, it's likely the logical expression will return the method ref
				// so make sure the parent is a safe usage
				continue
			case ast.KindExclamationEqualsToken, ast.KindExclamationEqualsEqualsToken, ast.KindEqualsEqualsToken, ast.KindEqualsEqualsEqualsToken, ast.KindInstanceOfKeyword:
				return true
			}
			if ast.IsLogicalOrCoalescingBinaryOperator(operatorKind) {
				continue
			}
			if ast.IsAssignmentExpression(parent, true) {
				return node == expr.Left || (ast.IsAccessExpression(node) && node.Expression().Kind == ast.KindSuperKeyword && ast.IsAccessExpression(expr.Left) && expr.Left.Expression().Kind == ast.KindThisKeyword)
			}
			return false
		case ast.KindNonNullExpression,
			ast.KindAsExpression,
			ast.KindTypeAssertionExpression:
			continue
		}
		return false
	}
	return false
}

func isNotImported(symbol *ast.Symbol, currentSourceFile *ast.SourceFile) bool {
	decl := symbol.ValueDeclaration()
	if decl == nil {
		// working around https://github.com/microsoft/TypeScript/issues/31294
		return false
	}

	return currentSourceFile != ast.GetSourceFileOfNode(decl)
}

var supportedGlobalTypes = []string{
	"NumberConstructor",
	"ObjectConstructor",
	"StringConstructor",
	"SymbolConstructor",
	"ArrayConstructor",
	"Array",
	"ProxyConstructor",
	"Console",
	"DateConstructor",
	"Atomics",
	"Math",
	"JSON",
}

func checkMethod(valueDeclaration *ast.Node, ignoreStatic bool) ( /* dangerous */ bool /* firstParamIsThis */, bool) {
	params := valueDeclaration.Parameters()

	firstParamIsThis := len(params) > 0 && ast.IsParameterDeclaration(params[0]) && ast.IsIdentifier(params[0].Name()) && params[0].Name().Text() == "this"

	thisArgIsVoid := firstParamIsThis && params[0].Type() != nil && params[0].Type().Kind == ast.KindVoidKeyword

	dangerous := !thisArgIsVoid && (!ignoreStatic || !utils.IncludesModifier(valueDeclaration, ast.KindStaticKeyword))

	return dangerous, firstParamIsThis
}

func checkIfMethod(symbol *ast.Symbol, ignoreStatic bool) ( /* dangerous */ bool /* firstParamIsThis */, bool) {
	valueDeclaration := symbol.ValueDeclaration()
	if valueDeclaration == nil {
		// working around https://github.com/microsoft/TypeScript/issues/31294
		return false, false
	}

	switch valueDeclaration.Kind {
	case ast.KindPropertyAssignment, ast.KindPropertyDeclaration:
		initializer := valueDeclaration.Initializer()
		if initializer == nil || !ast.IsFunctionExpression(initializer) {
			return false, false
		}

		return checkMethod(initializer, ignoreStatic)
	case ast.KindMethodDeclaration, ast.KindMethodSignature:
		return checkMethod(valueDeclaration, ignoreStatic)
	}

	return false, false
}

var UnboundMethodRule = rule.Rule{
	Name: "unbound-method",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		opts := utils.UnmarshalOptions[UnboundMethodOptions](options, "unbound-method")

		isSpecBoundBuiltinMethod := func(objectType *checker.Type, propertyName string) bool {
			// Intl.Collator.prototype.compare is a bound getter in ECMA-402,
			// but TypeScript declares it as an ordinary method. Only exempt the
			// method declared on the default-library Collator, including when
			// inherited by a subclass, but not a user-defined override.
			if propertyName != "compare" {
				return false
			}
			symbol := checker.Checker_getPropertyOfType(ctx.TypeChecker, objectType, propertyName)
			if symbol == nil || len(symbol.Declarations()) == 0 {
				return false
			}
			for _, declaration := range symbol.Declarations() {
				owner := declaration.Parent
				if owner == nil || !ast.IsInterfaceDeclaration(owner) || owner.Name().Text() != "Collator" || !utils.IsSourceFileDefaultLibrary(ctx.Program, ast.GetSourceFileOfNode(declaration)) {
					return false
				}
			}
			return true
		}

		// memberNode is the node whose type is the member's type: the property name
		// of a dot access or of a binding, or the whole element access expression.
		isNativelyBound := func(object *ast.Node, propertyName string, memberNode *ast.Node) bool {
			// We can't rely entirely on the type-level checks made at the end of this
			// function, because sometimes type declarations don't come from the
			// default library, but come from, for example, "@types/node". And we can't
			// tell if a method is unbound just by looking at its signature declared in
			// the interface.
			//
			// See related discussion https://github.com/typescript-eslint/typescript-eslint/pull/8952#discussion_r1576543310
			if ast.IsIdentifier(object) {
				if members, ok := nativelyBoundMembers[object.Text()]; ok {
					if _, ok := members[propertyName]; ok {
						objectSymbol := ctx.TypeChecker.GetSymbolAtLocation(object)
						if objectSymbol != nil && isNotImported(objectSymbol, ctx.SourceFile) {
							return true
						}
					}
				}
			}

			objectType := ctx.TypeChecker.GetTypeAtLocation(object)
			if isSpecBoundBuiltinMethod(objectType, propertyName) {
				return true
			}

			// if `${object.name}.${property.name}` doesn't match any of
			// the nativelyBoundMembers, then we fallback to type-level checks
			return utils.IsBuiltinSymbolLike(ctx.Program, ctx.TypeChecker, objectType, supportedGlobalTypes...) && utils.IsAnyBuiltinSymbolLike(ctx.Program, ctx.TypeChecker, ctx.TypeChecker.GetTypeAtLocation(memberNode))
		}

		// GetSymbolAtLocation returns nil for an element access expression, so
		// resolve the member from the key's type, as the checker does for
		// `obj["method"]`, `obj[key]` with a literal-typed key, and `obj[Symbol.iterator]`.
		getElementAccessPropertyName := func(node *ast.Node) (string, bool) {
			keyType := ctx.TypeChecker.GetTypeAtLocation(node.AsElementAccessExpression().ArgumentExpression)
			if keyType == nil || !checker.IsTypeUsableAsPropertyName(keyType) {
				return "", false
			}
			return checker.GetPropertyNameFromType(keyType), true
		}

		checkIfMethodAndReport := func(node *ast.Node, dangerousReference *ast.Node, symbol *ast.Symbol) bool {
			if symbol == nil {
				return false
			}

			dangerous, firstParamIsThis := checkIfMethod(symbol, opts.IgnoreStatic)

			if !dangerous {
				return false
			}

			if firstParamIsThis {
				ctx.ReportDiagnostic(buildUnboundDiagnostic(ctx.SourceFile, node, dangerousReference, buildUnboundMessage()))
			} else {
				ctx.ReportDiagnostic(buildUnboundDiagnostic(ctx.SourceFile, node, dangerousReference, buildUnboundWithoutThisAnnotationMessage()))
			}
			return true
		}

		checkBindingProperty := func(patternNode *ast.Node, initNode *ast.Node, propertyName *ast.Node, parentIsAssignmentPatternLike bool) {
			// Skip computed property names as they cannot be statically analyzed
			if ast.IsComputedPropertyName(propertyName) {
				return
			}

			if initNode != nil {
				if !isNativelyBound(initNode, propertyName.Text(), propertyName) {
					reported := checkIfMethodAndReport(propertyName, propertyName, checker.Checker_getPropertyOfType(ctx.TypeChecker, ctx.TypeChecker.GetTypeAtLocation(initNode), propertyName.Text()))
					if reported {
						return
					}
					// In assignment patterns, we should also check the type of
					// Foo's nativelyBound method because initNode might be used as
					// default value:
					//   function ({ nativelyBound }: Foo = NativeObject) {}
				} else if !parentIsAssignmentPatternLike {
					return
				}
			}

			utils.TypeRecurser(ctx.TypeChecker.GetTypeAtLocation(patternNode), func(t *checker.Type) bool {
				if isSpecBoundBuiltinMethod(t, propertyName.Text()) {
					return false
				}
				return checkIfMethodAndReport(propertyName, propertyName, checker.Checker_getPropertyOfType(ctx.TypeChecker, t, propertyName.Text()))
			})
		}

		return rule.RuleListeners{
			ast.KindPropertyAccessExpression: func(node *ast.Node) {
				if isSafeUse(node) || isNativelyBound(node.Expression(), node.Name().Text(), node.Name()) {
					return
				}

				checkIfMethodAndReport(node, node.Name(), ctx.TypeChecker.GetSymbolAtLocation(node))
			},
			ast.KindElementAccessExpression: func(node *ast.Node) {
				if isSafeUse(node) {
					return
				}
				propertyName, ok := getElementAccessPropertyName(node)
				if !ok || isNativelyBound(node.Expression(), propertyName, node) {
					return
				}

				objectType := checker.Checker_getApparentType(ctx.TypeChecker, ctx.TypeChecker.GetTypeAtLocation(node.Expression()))
				checkIfMethodAndReport(node, node.AsElementAccessExpression().ArgumentExpression, checker.Checker_getPropertyOfType(ctx.TypeChecker, objectType, propertyName))
			},

			rule.ListenerOnAllowPattern(ast.KindObjectLiteralExpression): func(node *ast.Node) {
				if !ast.IsAssignmentExpression(node.Parent, true) {
					return
				}

				initNode := node.Parent.AsBinaryExpression().Right

				for _, property := range node.AsObjectLiteralExpression().Properties.Nodes {
					if !ast.IsPropertyAssignment(property) && !ast.IsShorthandPropertyAssignment(property) {
						continue
					}

					checkBindingProperty(node, initNode, property.Name(), true)
				}
			},
			ast.KindObjectBindingPattern: func(node *ast.Node) {
				if isNodeInsideTypeDeclaration(node) {
					return
				}

				var initNode *ast.Node

				parentIsAssignmentPatternLike := ast.IsBindingElement(node.Parent) || ast.IsParameterDeclaration(node.Parent)
				if ast.IsVariableDeclaration(node.Parent) || parentIsAssignmentPatternLike {
					initNode = node.Parent.Initializer()
				}

				for _, property := range node.AsBindingPattern().Elements.Nodes {
					if !ast.IsBindingElement(property) {
						continue
					}

					bindingElem := property.AsBindingElement()
					propertyName := bindingElem.PropertyName
					if propertyName == nil {
						propertyName = bindingElem.Name()
					}
					if bindingElem.DotDotDotToken != nil || !ast.IsIdentifier(propertyName) {
						continue
					}

					checkBindingProperty(node, initNode, propertyName, parentIsAssignmentPatternLike)
				}
			},
		}
	},
}
