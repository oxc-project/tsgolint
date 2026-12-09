package no_unsafe_assignment

import (
	"fmt"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/checker"
	"github.com/microsoft/typescript-go/shim/core"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

func formatSenderType(senderType *checker.Type) string {
	if utils.IsIntrinsicErrorType(senderType) {
		return "error typed"
	}
	return "any"
}

func buildAnyAssignmentMessage(sender *checker.Type) rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "anyAssignment",
		Description: fmt.Sprintf("Unsafe assignment of an %v value.", formatSenderType(sender)),
	}
}
func buildAnyAssignmentThisMessage(sender *checker.Type) rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "anyAssignmentThis",
		Description: fmt.Sprintf("Unsafe assignment of an %v value. `this` is typed as `any`.", formatSenderType(sender)),
		Help:        "Enable `noImplicitThis` or add an explicit `this` parameter to the function.",
	}
}
func buildUnsafeArrayPatternMessage(sender *checker.Type) rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "unsafeArrayPattern",
		Description: fmt.Sprintf("Unsafe array destructuring of an %v array value.", formatSenderType(sender)),
	}
}
func buildUnsafeArrayPatternFromTupleMessage(sender *checker.Type) rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "unsafeArrayPatternFromTuple",
		Description: fmt.Sprintf("Unsafe array destructuring of a tuple element with an %v value.", formatSenderType(sender)),
	}
}
func buildUnsafeArraySpreadMessage(sender *checker.Type) rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "unsafeArraySpread",
		Description: fmt.Sprintf("Unsafe spread of an %v value in an array.", formatSenderType(sender)),
	}
}
func buildUnsafeAssignmentMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "unsafeAssignment",
		Description: "Unsafe assignment between incompatible types.",
	}
}

func buildUnsafeObjectPatternMessage(sender *checker.Type) rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "unsafeObjectPattern",
		Description: fmt.Sprintf("Unsafe object destructuring of a property with an %v value.", formatSenderType(sender)),
	}
}

func buildAssignmentDiagnostic(
	reportRange core.TextRange,
	senderType string,
	receiverType string,
	inferred bool,
	message rule.RuleMessage,
) rule.RuleDiagnostic {
	help := fmt.Sprintf("Assigned value has type `%s`; the target has type `%s`.", senderType, receiverType)
	if inferred {
		help = fmt.Sprintf("Assigned value has type `%s`, so the target is also inferred as `%s`.", senderType, receiverType)
	}
	if message.Help != "" {
		help += " " + message.Help
	} else {
		help += " Use a safely typed value or `unknown`, and narrow it before use."
	}
	message.Help = help
	return rule.RuleDiagnostic{Range: reportRange, Message: message}
}

func buildDestructureDiagnostic(
	receiverRange core.TextRange,
	senderType string,
	unsafeType string,
	message rule.RuleMessage,
) rule.RuleDiagnostic {
	message.Help = fmt.Sprintf("The destructured value has type `%s`, and this binding receives `%s`. Use a safely typed source or narrow the value before destructuring it.", senderType, unsafeType)
	return rule.RuleDiagnostic{Range: receiverRange, Message: message}
}

func buildArraySpreadDiagnostic(
	spreadRange core.TextRange,
	valueType string,
	message rule.RuleMessage,
) rule.RuleDiagnostic {
	message.Help = fmt.Sprintf("The spread value has type `%s`. Use a safely typed array or narrow the value before spreading it.", valueType)
	return rule.RuleDiagnostic{Range: spreadRange, Message: message}
}

func diagnosticTypeText(typeChecker *checker.Checker, t *checker.Type) string {
	if utils.IsIntrinsicErrorType(t) {
		return "error"
	}
	return typeChecker.TypeToString(t)
}

type comparisonType uint8

const (
	/** Do no assignment comparison */
	comparisonTypeNone comparisonType = iota
	/** Use the receiver's type for comparison */
	comparisonTypeBasic
	comparisonTypeContextual
)

func canSkipSenderTypeCheck(node *ast.Node, compType comparisonType) bool {
	node = ast.SkipParentheses(node)
	switch node.Kind {
	case ast.KindStringLiteral,
		ast.KindNumericLiteral,
		ast.KindBigIntLiteral,
		ast.KindRegularExpressionLiteral,
		ast.KindNoSubstitutionTemplateLiteral,
		ast.KindTrueKeyword,
		ast.KindFalseKeyword,
		ast.KindNullKeyword:
		return true
	case ast.KindPrefixUnaryExpression:
		expr := node.AsPrefixUnaryExpression()
		return (expr.Operator == ast.KindPlusToken || expr.Operator == ast.KindMinusToken) && ast.SkipParentheses(expr.Operand).Kind == ast.KindNumericLiteral
	case ast.KindArrowFunction,
		ast.KindFunctionExpression,
		ast.KindClassExpression:
		return true
	case ast.KindObjectLiteralExpression:
		return !utils.Some(node.AsObjectLiteralExpression().Properties.Nodes, ast.IsSpreadAssignment)
	case ast.KindArrayLiteralExpression:
		return compType == comparisonTypeNone && !utils.Some(node.AsArrayLiteralExpression().Elements.Nodes, ast.IsSpreadElement)
	default:
		return false
	}
}

var NoUnsafeAssignmentRule = rule.Rule{
	Name: "no-unsafe-assignment",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		compilerOptions := ctx.Program.Options()
		isNoImplicitThis := utils.IsStrictCompilerOptionEnabled(
			compilerOptions,
			compilerOptions.NoImplicitThis,
		)

		reportDestructure := func(receiverNode *ast.Node, senderType *checker.Type, unsafeType string, message rule.RuleMessage) {
			ctx.ReportDiagnostic(buildDestructureDiagnostic(
				utils.TrimNodeTextRange(ctx.SourceFile, receiverNode),
				diagnosticTypeText(ctx.TypeChecker, senderType),
				unsafeType,
				message,
			))
		}

		var checkArrayDestructure func(
			receiverNode *ast.Node,
			senderType *checker.Type,
			senderNode *ast.Node,
		) bool
		var checkObjectDestructure func(
			receiverNode *ast.Node,
			senderType *checker.Type,
			senderNode *ast.Node,
		) bool

		// returns true if the assignment reported
		checkObjectDestructure = func(
			receiverNode *ast.Node,
			senderType *checker.Type,
			senderNode *ast.Node,
		) bool {
			propertySymbols := checker.Checker_getPropertiesOfType(ctx.TypeChecker, senderType)
			if propertySymbols == nil {
				return false
			}
			properties := make(map[string]*checker.Type, len(propertySymbols))
			for _, property := range propertySymbols {
				properties[property.Name] = ctx.TypeChecker.GetTypeOfSymbolAtLocation(property, senderNode)
			}

			checkObjectProperty := func(propertyKey *ast.Node, propertyValue *ast.Node) bool {
				var key string
				if !ast.IsComputedPropertyName(propertyKey) {
					key = propertyKey.Text()
				} else if ast.IsLiteralExpression(propertyKey.Expression()) {
					key = propertyKey.Expression().Text()
				} else {
					// can't figure out the name, so skip it
					return false
				}

				senderType, ok := properties[key]
				if !ok {
					return false
				}

				// check for the any type first so we can handle {x: {y: z}} = {x: any}
				if utils.IsTypeAnyType(senderType) {
					reportDestructure(propertyValue, senderType, diagnosticTypeText(ctx.TypeChecker, senderType), buildUnsafeObjectPatternMessage(senderType))
					return true
				} else if ast.IsArrayBindingPattern(propertyValue) || ast.IsArrayLiteralExpression(propertyValue) {
					return checkArrayDestructure(
						propertyValue,
						senderType,
						senderNode,
					)
				} else if ast.IsObjectBindingPattern(propertyValue) || ast.IsObjectLiteralExpression(propertyValue) {
					return checkObjectDestructure(
						propertyValue,
						senderType,
						senderNode,
					)
				}
				return false
			}

			didReport := false
			if ast.IsObjectLiteralExpression(receiverNode) {
				for _, receiverProperty := range receiverNode.AsObjectLiteralExpression().Properties.Nodes {
					if ast.IsSpreadAssignment(receiverProperty) {
						// don't bother checking rest
						continue
					}

					if (ast.IsPropertyAssignment(receiverProperty) && checkObjectProperty(receiverProperty.Name(), receiverProperty.Initializer())) || (ast.IsShorthandPropertyAssignment(receiverProperty) && checkObjectProperty(receiverProperty.Name(), receiverProperty.Name())) {
						didReport = true
					}
				}
			} else if ast.IsObjectBindingPattern(receiverNode) {
				for _, receiverProperty := range receiverNode.AsBindingPattern().Elements.Nodes {
					property := receiverProperty.AsBindingElement()
					if property.DotDotDotToken != nil {
						// don't bother checking rest
						continue
					}

					propertyKey := property.PropertyName
					if propertyKey == nil {
						propertyKey = property.Name()
					}

					if checkObjectProperty(propertyKey, property.Name()) {
						didReport = true
					}
				}
			}

			return didReport
		}

		// returns true if the assignment reported
		checkObjectDestructureHelper := func(
			receiverNode *ast.Node,
			senderNode *ast.Node,
		) bool {
			if !ast.IsObjectBindingPattern(receiverNode) && !ast.IsObjectLiteralExpression(receiverNode) {
				return false
			}

			senderType := ctx.TypeChecker.GetTypeAtLocation(senderNode)

			return checkObjectDestructure(receiverNode, senderType, senderNode)
		}

		// returns true if the assignment reported
		checkArrayDestructure = func(
			receiverNode *ast.Node,
			senderType *checker.Type,
			senderNode *ast.Node,
		) bool {
			// any array
			// const [x] = ([] as any[]);
			if utils.IsTypeAnyArrayType(senderType, ctx.TypeChecker) {
				reportDestructure(receiverNode, senderType, "any", buildUnsafeArrayPatternMessage(senderType))
				return false
			}

			if !checker.IsTupleType(senderType) {
				return true
			}

			tupleElements := checker.Checker_getTypeArguments(ctx.TypeChecker, senderType)

			checkArrayElement := func(receiverElement *ast.Node, receiverIndex int) bool {
				if receiverElement == nil {
					return false
				}
				if receiverIndex >= len(tupleElements) {
					return false
				}
				senderType := tupleElements[receiverIndex]

				// check for the any type first so we can handle [[[x]]] = [any]
				if utils.IsTypeAnyType(senderType) {
					reportDestructure(receiverElement, senderType, diagnosticTypeText(ctx.TypeChecker, senderType), buildUnsafeArrayPatternFromTupleMessage(senderType))
					return true
				} else if ast.IsArrayBindingPattern(receiverElement) || ast.IsArrayLiteralExpression(receiverElement) {
					return checkArrayDestructure(
						receiverElement,
						senderType,
						senderNode,
					)
				} else if ast.IsObjectBindingPattern(receiverElement) || ast.IsObjectLiteralExpression(receiverElement) {
					return checkObjectDestructure(
						receiverElement,
						senderType,
						senderNode,
					)
				}

				return false
			}

			// tuple with any
			// const [x] = [1 as any];
			didReport := false
			if ast.IsArrayLiteralExpression(receiverNode) {
				for receiverIndex, receiverElement := range receiverNode.AsArrayLiteralExpression().Elements.Nodes {
					if ast.IsSpreadElement(receiverElement) || ast.IsOmittedExpression(receiverElement) {
						// rests aren't a 1:1 assignment, and holes don't assign anything
						continue
					}

					if checkArrayElement(receiverElement, receiverIndex) {
						didReport = true
					}
				}
			} else if ast.IsArrayBindingPattern(receiverNode) {
				for receiverIndex, receiverElement := range receiverNode.AsBindingPattern().Elements.Nodes {
					elem := receiverElement.AsBindingElement()
					if elem.DotDotDotToken != nil {
						// don't handle rests as they're not a 1:1 assignment
						continue
					}

					if checkArrayElement(receiverElement.Name(), receiverIndex) {
						// TODO(port): in original rule didReport was reassigned every time. isn't it a bug?
						didReport = true
					}
				}
			}

			return didReport
		}

		// returns true if the assignment reported
		checkArrayDestructureHelper := func(
			receiverNode *ast.Node,
			senderNode *ast.Node,
		) bool {
			if !ast.IsArrayBindingPattern(receiverNode) && !ast.IsArrayLiteralExpression(receiverNode) {
				return false
			}

			senderType := ctx.TypeChecker.GetTypeAtLocation(senderNode)

			return checkArrayDestructure(receiverNode, senderType, senderNode)
		}

		// returns true if the assignment reported
		checkAssignment := func(
			receiverNode *ast.Node,
			senderNode *ast.Node,
			reportRange core.TextRange,
			compType comparisonType,
		) bool {
			// Fast path: return early when we know that the sender definitely cannot have an `any` type,
			// because it is syntactically impossible given the sender's node kind.
			if canSkipSenderTypeCheck(senderNode, compType) {
				return false
			}

			senderType := ctx.TypeChecker.GetTypeAtLocation(senderNode)

			getReceiverType := func() *checker.Type {
				if compType == comparisonTypeContextual {
					if !ast.IsJsxAttribute(receiverNode.Parent) || !utils.IsTypeAnyType(senderType) {
						if receiverType := checker.Checker_getContextualType(ctx.TypeChecker, senderNode, checker.ContextFlagsNone); receiverType != nil {
							return receiverType
						}
					}
					if receiverType := utils.GetContextualType(ctx.TypeChecker, receiverNode); receiverType != nil {
						return receiverType
					}
				}
				return ctx.TypeChecker.GetTypeAtLocation(receiverNode)
			}

			if utils.IsTypeAnyType(senderType) {
				receiverType := getReceiverType()

				// handle cases when we assign any ==> unknown.
				if utils.IsTypeUnknownType(receiverType) {
					return false
				}

				diagnosticReceiverType := receiverType
				if ast.IsJsxAttribute(receiverNode.Parent) {
					if contextualType := utils.GetContextualType(ctx.TypeChecker, senderNode); contextualType != nil {
						diagnosticReceiverType = contextualType
					}
					if utils.IsTypeUnknownType(diagnosticReceiverType) {
						attributesType := checker.Checker_getApparentTypeOfContextualType(ctx.TypeChecker, receiverNode.Parent.Parent, checker.ContextFlagsNone)
						if attributesType != nil {
							if propType := checker.Checker_getTypeOfPropertyOrIndexSignatureOfType(ctx.TypeChecker, attributesType, receiverNode.Text()); propType != nil {
								diagnosticReceiverType = propType
							}
						}
					}
				}

				if !isNoImplicitThis {
					// `var foo = this`
					thisExpression := utils.GetThisExpression(senderNode)
					if thisExpression != nil {
						thisType := utils.GetConstrainedTypeAtLocation(ctx.TypeChecker, thisExpression)
						if utils.IsTypeAnyType(thisType) {
							ctx.ReportDiagnostic(buildAssignmentDiagnostic(
								reportRange,
								diagnosticTypeText(ctx.TypeChecker, senderType),
								diagnosticTypeText(ctx.TypeChecker, diagnosticReceiverType),
								compType == comparisonTypeNone,
								buildAnyAssignmentThisMessage(senderType),
							))
							return true
						}
					}
				}

				ctx.ReportDiagnostic(buildAssignmentDiagnostic(
					reportRange,
					diagnosticTypeText(ctx.TypeChecker, senderType),
					diagnosticTypeText(ctx.TypeChecker, diagnosticReceiverType),
					compType == comparisonTypeNone,
					buildAnyAssignmentMessage(senderType),
				))
				return true
			}

			if compType == comparisonTypeNone {
				return false
			}
			if !checker.IsNonDeferredTypeReference(senderType) {
				return false
			}

			receiverType := getReceiverType()

			receiver, sender, unsafe := utils.IsUnsafeAssignment(
				senderType,
				receiverType,
				ctx.TypeChecker,
				senderNode,
			)
			if !unsafe {
				return false
			}

			ctx.ReportDiagnostic(buildAssignmentDiagnostic(
				reportRange,
				diagnosticTypeText(ctx.TypeChecker, sender),
				diagnosticTypeText(ctx.TypeChecker, receiver),
				false,
				buildUnsafeAssignmentMessage(),
			))
			return true
		}

		getComparisonType := func(
			nodeWithTypeAnnotation *ast.Node,
		) comparisonType {
			if nodeWithTypeAnnotation.Type() != nil {
				// if there's a type annotation, we can do a comparison
				return comparisonTypeBasic
			}
			// no type annotation means the variable's type will just be inferred, thus equal
			return comparisonTypeNone
		}

		checkAssignmentFull := func(id *ast.Node, init *ast.Node, reportRange core.TextRange) {
			if id == nil || init == nil {
				return
			}
			didReport := checkAssignment(
				id,
				init,
				reportRange,
				// the variable already has some form of a type to compare against
				comparisonTypeBasic,
			)

			if !didReport {
				didReport = checkArrayDestructureHelper(id, init)
			}
			if !didReport {
				checkObjectDestructureHelper(id, init)
			}
		}

		return rule.RuleListeners{
			// ESTree PropertyDefinition, AccessorProperty
			ast.KindPropertyDeclaration: func(node *ast.Node) {
				initializer := node.Initializer()
				if initializer == nil {
					return
				}
				checkAssignment(
					node.Name(),
					initializer,
					utils.TrimNodeTextRange(ctx.SourceFile, node),
					getComparisonType(node),
				)
			},

			// ESTree AssignmentExpression, AssignmentPattern
			ast.KindBinaryExpression: func(node *ast.Node) {
				if !ast.IsAssignmentExpression(node, true) {
					return
				}

				expr := node.AsBinaryExpression()
				checkAssignmentFull(
					expr.Left,
					expr.Right,
					utils.TrimNodeTextRange(ctx.SourceFile, node),
				)
			},

			// ESTree AssignmentPattern
			ast.KindBindingElement: func(node *ast.Node) {
				if initializer := node.Initializer(); initializer != nil {
					checkAssignmentFull(node.Name(), initializer, utils.TrimNodeTextRange(ctx.SourceFile, node.Name()).WithEnd(node.End()))
				}
			},
			// ESTree AssignmentPattern
			ast.KindParameter: func(node *ast.Node) {
				if initializer := node.Initializer(); initializer != nil {
					reportRange := utils.TrimNodeTextRange(ctx.SourceFile, node)
					if ast.HasSyntacticModifier(node, ast.ModifierFlagsParameterPropertyModifier) {
						reportRange = utils.TrimNodeTextRange(ctx.SourceFile, node.Name()).WithEnd(node.End())
					}
					checkAssignmentFull(node.Name(), initializer, reportRange)
				}
			},
			// ESTree AssignmentPattern
			ast.KindShorthandPropertyAssignment: func(node *ast.Node) {
				assignment := node.AsShorthandPropertyAssignment()
				if initializer := assignment.ObjectAssignmentInitializer; initializer != nil {
					checkAssignmentFull(assignment.Name(), initializer, utils.TrimNodeTextRange(ctx.SourceFile, node))
				}
			},

			ast.KindVariableDeclaration: func(node *ast.Node) {
				init := node.Initializer()
				if init == nil {
					return
				}

				id := node.Name()
				didReport := checkAssignment(
					id,
					init,
					utils.TrimNodeTextRange(ctx.SourceFile, node),
					getComparisonType(node),
				)

				if !didReport {
					didReport = checkArrayDestructureHelper(id, init)
				}
				if !didReport {
					checkObjectDestructureHelper(id, init)
				}
			},

			// object pattern props are checked via assignments
			rule.ListenerOnNotAllowPattern(ast.KindObjectLiteralExpression): func(node *ast.Node) {
				for _, node := range node.AsObjectLiteralExpression().Properties.Nodes {
					var init *ast.Node
					if ast.IsPropertyAssignment(node) {
						init = node.Initializer()
					} else if ast.IsShorthandPropertyAssignment(node) {
						init = node.Name()
					} else {
						continue
					}

					if init == nil {
						continue
					}

					checkAssignment(
						node.Name(),
						ast.SkipParentheses(init),
						utils.TrimNodeTextRange(ctx.SourceFile, node),
						comparisonTypeContextual,
					)
				}
			},

			rule.ListenerOnNotAllowPattern(ast.KindArrayLiteralExpression): func(node *ast.Node) {
				for _, node := range node.AsArrayLiteralExpression().Elements.Nodes {
					if !ast.IsSpreadElement(node) {
						continue
					}

					restType := ctx.TypeChecker.GetTypeAtLocation(node.Expression())
					if utils.IsTypeAnyType(restType) || utils.IsTypeAnyArrayType(restType, ctx.TypeChecker) {
						nodeRange := utils.TrimNodeTextRange(ctx.SourceFile, node)
						ctx.ReportDiagnostic(buildArraySpreadDiagnostic(
							nodeRange,
							diagnosticTypeText(ctx.TypeChecker, restType),
							buildUnsafeArraySpreadMessage(restType),
						))
					}
				}
			},

			ast.KindJsxAttribute: func(node *ast.Node) {
				init := node.Initializer()
				if init == nil || init.Kind != ast.KindJsxExpression {
					return
				}

				expr := init.AsJsxExpression().Expression
				if expr == nil {
					return
				}

				checkAssignment(
					node.Name(),
					expr,
					utils.TrimNodeTextRange(ctx.SourceFile, expr),
					comparisonTypeContextual,
				)
			},
		}
	},
}
