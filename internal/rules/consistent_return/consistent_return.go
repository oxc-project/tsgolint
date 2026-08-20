package consistent_return

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/microsoft/TypeScript/tsc/shim/ast"
	"github.com/microsoft/TypeScript/tsc/shim/checker"
	"github.com/microsoft/TypeScript/tsc/shim/core"
	"github.com/microsoft/TypeScript/tsc/shim/scanner"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

func buildMissingReturnMessage(functionNameWithKind string) rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "missingReturn",
		Description: "Expected to return a value at the end of " + functionNameWithKind + ".",
	}
}

func buildMissingReturnValueMessage(functionNameWithKind string) rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "missingReturnValue",
		Description: functionNameWithKind + " expected a return value.",
	}
}

func buildUnexpectedReturnValueMessage(functionNameWithKind string) rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "unexpectedReturnValue",
		Description: functionNameWithKind + " expected no return value.",
	}
}

type functionState struct {
	node                     *ast.Node
	upper                    *functionState
	hasReturn                bool
	hasReturnValue           bool
	allowsVoidReturn         bool
	allowsVoidReturnComputed bool
	messageId                string
}

func getFunctionNameWithKind(sourceFile *ast.SourceFile, node *ast.Node) string {
	kindPrefix := "Function"
	if ast.GetFunctionFlags(node)&ast.FunctionFlagsAsync != 0 {
		kindPrefix = "Async function"
	}

	nameNode := ast.GetNameOfDeclaration(node)
	if nameNode == nil {
		return kindPrefix
	}

	nameText := ""
	if ast.IsIdentifier(nameNode) {
		nameText = nameNode.AsIdentifier().Text
	} else {
		nameRange := utils.TrimNodeTextRange(sourceFile, nameNode)
		nameText = strings.TrimSpace(sourceFile.Text()[nameRange.Pos():nameRange.End()])
	}

	if nameText == "" {
		return kindPrefix
	}

	return fmt.Sprintf("%s '%s'", kindPrefix, nameText)
}

// isConstructor reports whether ESLint's consistent-return skips the implicit return check for
// node: class constructors and functions whose name starts with an uppercase letter.
func isConstructor(node *ast.Node) bool {
	if ast.IsConstructorDeclaration(node) {
		return true
	}
	if !ast.IsFunctionDeclaration(node) && !ast.IsFunctionExpression(node) {
		return false
	}
	name := node.Name()
	if name == nil {
		return false
	}
	first, _ := utf8.DecodeRuneInString(name.Text())
	return unicode.ToLower(first) != first
}

// getImplicitReturnRange returns where ESLint's consistent-return reports a missing return at
// the end of node: the `=>` of an arrow function, the key of a method, or else the function's
// name or first token.
func getImplicitReturnRange(sourceFile *ast.SourceFile, node *ast.Node) core.TextRange {
	switch node.Kind {
	case ast.KindArrowFunction:
		return utils.TrimNodeTextRange(sourceFile, node.AsArrowFunction().EqualsGreaterThanToken)
	case ast.KindMethodDeclaration, ast.KindGetAccessor, ast.KindSetAccessor:
		if ast.IsMethodDeclaration(node) || ast.IsClassLike(node.Parent) {
			name := node.Name()
			if ast.IsComputedPropertyName(name) {
				name = ast.SkipParentheses(name.Expression())
			}
			return utils.TrimNodeTextRange(sourceFile, name)
		}
		return scanner.GetRangeOfTokenAtPosition(sourceFile, node.ParameterList().Pos()-1)
	}

	if name := node.Name(); name != nil {
		return utils.TrimNodeTextRange(sourceFile, name)
	}
	pos := node.Pos()
	if modifiers := node.Modifiers(); modifiers != nil {
		for _, modifier := range modifiers.Nodes {
			if modifier.Kind == ast.KindAsyncKeyword {
				return utils.TrimNodeTextRange(sourceFile, modifier)
			}
		}
		pos = modifiers.End()
	}
	return scanner.GetRangeOfTokenAtPosition(sourceFile, pos)
}

func isPromiseVoid(typeChecker *checker.Checker, node *ast.Node, t *checker.Type, visited map[*checker.Type]struct{}) bool {
	if _, ok := visited[t]; ok {
		return false
	}
	visited[t] = struct{}{}

	if !utils.IsObjectType(t) || checker.Type_objectFlags(t)&checker.ObjectFlagsReference == 0 || !utils.IsThenableType(typeChecker, node, t) {
		return false
	}

	typeArguments := checker.Checker_getTypeArguments(typeChecker, t)
	if len(typeArguments) == 0 {
		return false
	}

	awaitedType := typeArguments[0]
	if utils.Some(utils.UnionTypeParts(awaitedType), utils.IsTypeVoidType) {
		return true
	}

	return isPromiseVoid(typeChecker, node, awaitedType, visited)
}

func isReturnVoidOrThenableVoid(ctx rule.RuleContext, functionNode *ast.Node) bool {
	functionType := ctx.TypeChecker.GetTypeAtLocation(functionNode)
	callSignatures := utils.GetCallSignatures(ctx.TypeChecker, functionType)
	if len(callSignatures) == 0 {
		return false
	}

	functionFlags := ast.GetFunctionFlags(functionNode)
	isAsyncFunction := functionFlags&ast.FunctionFlagsAsync != 0

	return utils.Some(callSignatures, func(signature *checker.Signature) bool {
		returnType := checker.Checker_getReturnTypeOfSignature(ctx.TypeChecker, signature)
		if isAsyncFunction {
			return isPromiseVoid(ctx.TypeChecker, functionNode, returnType, map[*checker.Type]struct{}{})
		}

		return utils.Some(utils.UnionTypeParts(returnType), utils.IsIntrinsicVoidType)
	})
}

func getHasReturnValue(ctx rule.RuleContext, node *ast.ReturnStatement, treatUndefinedAsUnspecified bool) bool {
	if node.Expression == nil {
		return false
	}

	if !treatUndefinedAsUnspecified {
		return true
	}

	returnValueType := ctx.TypeChecker.GetTypeAtLocation(node.Expression)
	if checker.Type_flags(returnValueType) == checker.TypeFlagsUndefined {
		return false
	}

	return !utils.IsUndefinedLiteral(ast.SkipParentheses(node.Expression))
}

func reportMismatchedReturnStatement(ctx rule.RuleContext, node *ast.Node, currentFunction *functionState) {
	switch currentFunction.messageId {
	case "missingReturnValue":
		ctx.ReportNode(node, buildMissingReturnValueMessage(getFunctionNameWithKind(ctx.SourceFile, currentFunction.node)))
	case "unexpectedReturnValue":
		ctx.ReportNode(node, buildUnexpectedReturnValueMessage(getFunctionNameWithKind(ctx.SourceFile, currentFunction.node)))
	}
}

var ConsistentReturnRule = rule.Rule{
	Name: "consistent-return",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		opts := utils.UnmarshalOptions[ConsistentReturnOptions](options, "consistent-return")

		var currentFunction *functionState

		// allowsVoidReturn lazily computes (and memoizes) whether the function may
		// legitimately return void/thenable-void. This requires a GetTypeAtLocation
		// call, which we defer until a bare return statement actually needs it —
		// most functions never reach that branch.
		allowsVoidReturn := func(fn *functionState) bool {
			if !fn.allowsVoidReturnComputed {
				fn.allowsVoidReturn = isReturnVoidOrThenableVoid(ctx, fn.node)
				fn.allowsVoidReturnComputed = true
			}
			return fn.allowsVoidReturn
		}

		enterFunction := func(node *ast.Node) {
			currentFunction = &functionState{
				node:  node,
				upper: currentFunction,
			}
		}

		exitFunction := func(_node *ast.Node) {
			if currentFunction != nil {
				node := currentFunction.node
				if currentFunction.hasReturnValue &&
					node.Flags&ast.NodeFlagsHasImplicitReturn != 0 &&
					!isConstructor(node) {
					name := getFunctionNameWithKind(ctx.SourceFile, node)
					ctx.ReportRange(getImplicitReturnRange(ctx.SourceFile, node), buildMissingReturnMessage(strings.ToLower(name[:1])+name[1:]))
				}
				currentFunction = currentFunction.upper
			}
		}

		onReturnStatement := func(node *ast.Node) {
			if currentFunction == nil {
				return
			}

			returnStatement := node.AsReturnStatement()
			if returnStatement.Expression == nil && allowsVoidReturn(currentFunction) {
				return
			}

			hasReturnValue := getHasReturnValue(ctx, returnStatement, opts.TreatUndefinedAsUnspecified)

			if !currentFunction.hasReturn {
				currentFunction.hasReturn = true
				currentFunction.hasReturnValue = hasReturnValue
				if hasReturnValue {
					currentFunction.messageId = "missingReturnValue"
				} else {
					currentFunction.messageId = "unexpectedReturnValue"
				}
				return
			}

			if currentFunction.hasReturnValue != hasReturnValue {
				reportMismatchedReturnStatement(ctx, node, currentFunction)
			}
		}

		return rule.RuleListeners{
			ast.KindFunctionDeclaration:                      enterFunction,
			rule.ListenerOnExit(ast.KindFunctionDeclaration): exitFunction,
			ast.KindFunctionExpression:                       enterFunction,
			rule.ListenerOnExit(ast.KindFunctionExpression):  exitFunction,
			ast.KindArrowFunction:                            enterFunction,
			rule.ListenerOnExit(ast.KindArrowFunction):       exitFunction,
			ast.KindMethodDeclaration:                        enterFunction,
			rule.ListenerOnExit(ast.KindMethodDeclaration):   exitFunction,
			ast.KindConstructor:                              enterFunction,
			rule.ListenerOnExit(ast.KindConstructor):         exitFunction,
			ast.KindGetAccessor:                              enterFunction,
			rule.ListenerOnExit(ast.KindGetAccessor):         exitFunction,
			ast.KindSetAccessor:                              enterFunction,
			rule.ListenerOnExit(ast.KindSetAccessor):         exitFunction,
			ast.KindReturnStatement:                          onReturnStatement,
		}
	},
}
