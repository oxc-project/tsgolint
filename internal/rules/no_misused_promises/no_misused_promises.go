package no_misused_promises

import (
	"fmt"
	"slices"

	"github.com/go-json-experiment/json"
	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/checker"
	"github.com/microsoft/typescript-go/shim/core"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

func buildConditionalMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "conditional",
		Description: "Expected non-Promise value in a boolean conditional.",
	}
}
func buildPredicateMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "predicate",
		Description: "Expected a non-Promise value to be returned.",
	}
}
func buildSpreadMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "spread",
		Description: "Expected a non-Promise value to be spread in an object.",
	}
}
func buildVoidReturnArgumentMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "voidReturnArgument",
		Description: "Promise returned in function argument where a void return was expected.",
	}
}
func buildVoidReturnAttributeMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "voidReturnAttribute",
		Description: "Promise-returning function provided to attribute where a void return was expected.",
	}
}
func buildVoidReturnInheritedMethodMessage(heritageTypeName string) rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "voidReturnInheritedMethod",
		Description: fmt.Sprintf("Promise-returning method provided where a void return was expected by extended/implemented type '%v'.", heritageTypeName),
	}
}
func buildVoidReturnPropertyMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "voidReturnProperty",
		Description: "Promise-returning function provided to property where a void return was expected.",
	}
}
func buildVoidReturnReturnValueMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "voidReturnReturnValue",
		Description: "Promise-returning function provided to return value where a void return was expected.",
	}
}
func buildVoidReturnVariableMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "voidReturnVariable",
		Description: "Promise-returning function provided to variable where a void return was expected.",
	}
}

var NoMisusedPromisesRule = rule.Rule{
	Name: "no-misused-promises",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		opts := utils.UnmarshalOptions[NoMisusedPromisesOptions](options, "no-misused-promises")

		// Helper function to create default ChecksVoidReturnOptions
		defaultChecksVoidReturnOpts := func() *ChecksVoidReturnOptions {
			return &ChecksVoidReturnOptions{
				Arguments:        true,
				Attributes:       true,
				InheritedMethods: true,
				Properties:       true,
				Returns:          true,
				Variables:        true,
			}
		}

		checksConditionals := true
		flagUnions := ChecksConditionalsOptionsFlagUnionsNone
		switch value := opts.ChecksConditionals.(type) {
		case bool:
			checksConditionals = value
		case map[string]any:
			jsonBytes, err := json.Marshal(value)
			if err != nil {
				break
			}
			var conditionalOpts ChecksConditionalsOptions
			if err := json.Unmarshal(jsonBytes, &conditionalOpts); err == nil {
				flagUnions = conditionalOpts.FlagUnions
			}
		}

		// Handle checksVoidReturn which can be either a boolean or an object
		checksVoidReturn := true
		var checksVoidReturnOpts *ChecksVoidReturnOptions

		if opts.ChecksVoidReturn != nil {
			switch v := opts.ChecksVoidReturn.(type) {
			case bool:
				checksVoidReturn = v
				if v {
					// If true, use default nested options
					checksVoidReturnOpts = defaultChecksVoidReturnOpts()
				}
			case map[string]any:
				// It's an object, unmarshal it as ChecksVoidReturnOptions
				checksVoidReturn = true
				jsonBytes, err := json.Marshal(v)
				if err != nil {
					// If marshaling fails, use default options
					checksVoidReturnOpts = defaultChecksVoidReturnOpts()
					break
				}
				var voidReturnOpts ChecksVoidReturnOptions
				if err := json.Unmarshal(jsonBytes, &voidReturnOpts); err == nil {
					checksVoidReturnOpts = &voidReturnOpts
				} else {
					// If unmarshaling fails, use default options
					checksVoidReturnOpts = defaultChecksVoidReturnOpts()
				}
			}
		} else {
			// Default behavior
			checksVoidReturnOpts = defaultChecksVoidReturnOpts()
		}

		anySignatureIsThenableType := func(
			node *ast.Node,
			t *checker.Type,
		) bool {
			return utils.Some(utils.GetCallSignatures(ctx.TypeChecker, t), func(sig *checker.Signature) bool {
				return utils.IsThenableType(ctx.TypeChecker, node, checker.Checker_getReturnTypeOfSignature(ctx.TypeChecker, sig))
			})
		}

		returnsThenable := func(node *ast.Node) bool {
			t := checker.Checker_getApparentType(ctx.TypeChecker, ctx.TypeChecker.GetTypeAtLocation(node))
			return utils.Some(utils.UnionTypeParts(t), func(t *checker.Type) bool {
				return anySignatureIsThenableType(node, t)
			})
		}

		type voidExpectation struct {
			declaration *ast.Node
			t           *checker.Type
		}

		localExpectationForDeclaration := func(declaration *ast.Node, t *checker.Type) *voidExpectation {
			if declaration != nil && ast.GetSourceFileOfNode(declaration) == ctx.SourceFile {
				return &voidExpectation{declaration: declaration, t: t}
			}
			return nil
		}

		localExpectationForSymbol := func(symbol *ast.Symbol, t *checker.Type) *voidExpectation {
			if symbol == nil {
				return nil
			}
			declarations := make([]*ast.Node, 0, len(symbol.Declarations)+1)
			if symbol.ValueDeclaration != nil {
				declarations = append(declarations, symbol.ValueDeclaration)
			}
			declarations = append(declarations, symbol.Declarations...)
			for _, declaration := range declarations {
				if expectation := localExpectationForDeclaration(declaration, t); expectation != nil {
					return expectation
				}
			}
			return nil
		}

		expectationRange := func(expectation *voidExpectation) core.TextRange {
			declaration := expectation.declaration
			if declaration.Type() != nil {
				return utils.TrimNodeTextRange(ctx.SourceFile, declaration.Type())
			}
			if declaration.Name() != nil {
				return utils.TrimNodeTextRange(ctx.SourceFile, declaration.Name())
			}
			return utils.TrimNodeTextRange(ctx.SourceFile, declaration)
		}

		promiseRange := func(node *ast.Node) core.TextRange {
			node = ast.SkipParentheses(node)
			if ast.IsFunctionLike(node) {
				if node.Type() != nil {
					return utils.TrimNodeTextRange(ctx.SourceFile, node.Type())
				}
				if ast.IsArrowFunction(node) {
					return utils.TrimNodeTextRange(ctx.SourceFile, node.AsArrowFunction().EqualsGreaterThanToken)
				}
				return utils.GetFunctionHeadLoc(ctx.SourceFile, node)
			}
			return utils.TrimNodeTextRange(ctx.SourceFile, node)
		}

		buildDiagnostic := func(
			node *ast.Node,
			primaryRange core.TextRange,
			message rule.RuleMessage,
			expectation *voidExpectation,
		) rule.RuleDiagnostic {
			t := ctx.TypeChecker.GetTypeAtLocation(node)
			valueDescription := "This expression"
			if ast.IsFunctionLike(ast.SkipParentheses(node)) || len(utils.GetCallSignatures(ctx.TypeChecker, t)) != 0 {
				valueDescription = "This callback"
			}
			diagnostic := rule.RuleDiagnostic{
				Range:   primaryRange,
				Message: message,
				LabeledRanges: []rule.RuleLabeledRange{{
					Label: fmt.Sprintf("%s has type `%s`.", valueDescription, ctx.TypeChecker.TypeToString(t)),
					Range: promiseRange(node),
				}},
			}
			if expectation != nil && expectation.t != nil {
				diagnostic.LabeledRanges = append(diagnostic.LabeledRanges, rule.RuleLabeledRange{
					Label: fmt.Sprintf(
						"This context accepts a `void`-returning callback through type `%s`.",
						ctx.TypeChecker.TypeToString(expectation.t),
					),
					Range: expectationRange(expectation),
				})
			}
			return diagnostic
		}

		reportNode := func(node *ast.Node, message rule.RuleMessage, expectation *voidExpectation) {
			ctx.ReportDiagnostic(buildDiagnostic(node, promiseRange(node), message, expectation))
		}

		checkArrayPredicates := func(node *ast.Node) {
			parent := node.Parent

			if !ast.IsCallExpression(parent) {
				return
			}

			expr := parent.AsCallExpression()
			arguments := expr.Arguments.Nodes
			if len(arguments) == 0 {
				return
			}

			callback := arguments[0]

			if utils.IsArrayMethodCallWithPredicate(ctx.TypeChecker, expr) && returnsThenable(callback) {
				reportNode(callback, buildPredicateMessage(), nil)
			}
		}

		isFunctionParam := func(
			param *ast.Symbol,
			node *ast.Node,
		) bool {
			t := checker.Checker_getApparentType(ctx.TypeChecker, ctx.TypeChecker.GetTypeOfSymbolAtLocation(param, node))
			if t == nil {
				return false
			}
			return utils.Some(utils.UnionTypeParts(t), func(t *checker.Type) bool {
				return len(utils.GetCallSignatures(ctx.TypeChecker, t)) != 0
			})
		}

		// Variation on the thenable check which requires all forms of the type (read:
		// alternates in a union) to be thenable. Otherwise, you might be trying to
		// check if something is defined or undefined and get caught because one of the
		// branches is thenable.
		isAlwaysThenable := func(node *ast.Node) bool {
			t := ctx.TypeChecker.GetTypeAtLocation(node)

			for _, subType := range utils.UnionTypeParts(checker.Checker_getApparentType(ctx.TypeChecker, t)) {
				thenProp := checker.Checker_getPropertyOfType(ctx.TypeChecker, subType, "then")

				// If one of the alternates has no then property, it is not thenable in all
				// cases.
				if thenProp == nil {
					return false
				}

				// We walk through each variation of the then property. Since we know it
				// exists at this point, we just need at least one of the alternates to
				// be of the right form to consider it thenable.
				thenType := ctx.TypeChecker.GetTypeOfSymbolAtLocation(thenProp, node)
				hasThenableSignature := false
				for _, subType := range utils.UnionTypeParts(thenType) {
					for _, signature := range utils.GetCallSignatures(ctx.TypeChecker, subType) {
						params := checker.Signature_parameters(signature)
						if len(params) != 0 && isFunctionParam(params[0], node) {
							hasThenableSignature = true
						}
					}

					// We only need to find one variant of the then property that has a
					// function signature for it to be thenable.
					if hasThenableSignature {
						break
					}
				}

				// If no flavors of the then property are thenable, we don't consider the
				// overall type to be thenable
				if !hasThenableSignature {
					return false
				}
			}

			// If all variants are considered thenable (i.e. haven't returned false), we
			// consider the overall type thenable
			return true
		}

		isSometimesThenable := func(node *ast.Node) bool {
			t := checker.Checker_getApparentType(ctx.TypeChecker, ctx.TypeChecker.GetTypeAtLocation(node))
			return utils.Some(utils.UnionTypeParts(t), func(t *checker.Type) bool {
				return utils.IsThenableType(ctx.TypeChecker, node, t)
			})
		}

		hasMatchingPromiseTypeArgument := func(node *ast.Node) bool {
			unionConstituents := utils.UnionTypeParts(checker.Checker_getApparentType(ctx.TypeChecker, ctx.TypeChecker.GetTypeAtLocation(node)))
			promiseTypes := map[*checker.Type]struct{}{}
			nonPromiseUnionConstituents := make([]*checker.Type, 0, len(unionConstituents))
			for _, t := range unionConstituents {
				if utils.IsThenableType(ctx.TypeChecker, node, t) {
					promiseTypes[t] = struct{}{}
				} else {
					nonPromiseUnionConstituents = append(nonPromiseUnionConstituents, t)
				}
			}
			if len(promiseTypes) == 0 {
				return false
			}

			awaitedTypeConstituents := []*checker.Type{}
			for _, promiseType := range unionConstituents {
				if _, ok := promiseTypes[promiseType]; !ok {
					continue
				}
				awaitedType := checker.Checker_getAwaitedType(ctx.TypeChecker, promiseType)
				if awaitedType == nil {
					return false
				}
				awaitedTypeConstituents = append(awaitedTypeConstituents, utils.UnionTypeParts(awaitedType)...)
			}

			typeSet := func(types []*checker.Type) map[*checker.Type]struct{} {
				set := make(map[*checker.Type]struct{}, len(types))
				for _, t := range types {
					set[t] = struct{}{}
				}
				return set
			}
			nonPromiseTypeSet := typeSet(nonPromiseUnionConstituents)
			awaitedTypeSet := typeSet(awaitedTypeConstituents)

			hasEquivalentType := func(t *checker.Type, candidates []*checker.Type, candidateSet map[*checker.Type]struct{}) bool {
				if _, ok := candidateSet[t]; ok {
					return true
				}
				return utils.Some(candidates, func(candidate *checker.Type) bool {
					return checker.Checker_isTypeAssignableTo(ctx.TypeChecker, t, candidate) &&
						checker.Checker_isTypeAssignableTo(ctx.TypeChecker, candidate, t)
				})
			}

			return utils.Every(nonPromiseUnionConstituents, func(t *checker.Type) bool {
				return hasEquivalentType(t, awaitedTypeConstituents, awaitedTypeSet)
			}) && utils.Every(awaitedTypeConstituents, func(awaited *checker.Type) bool {
				return hasEquivalentType(awaited, nonPromiseUnionConstituents, nonPromiseTypeSet)
			})
		}

		checkedNodes := map[*ast.Node](struct{}){}

		var checkConditional func(
			node *ast.Expression,
			isTestExpr bool,
		)
		checkConditional = func(
			node *ast.Expression,
			isTestExpr bool,
		) {
			if node == nil {
				return
			}
			// prevent checking the same node multiple times
			if _, ok := checkedNodes[node]; ok {
				return
			}
			checkedNodes[node] = struct{}{}

			node = ast.SkipParentheses(node)

			if ast.IsBinaryExpression(node) && ast.IsLogicalExpression(node) {
				expr := node.AsBinaryExpression()
				// ignore the left operand for nullish coalescing expressions not in a context of a test expression
				if expr.OperatorToken.Kind != ast.KindQuestionQuestionToken || isTestExpr {
					checkConditional(expr.Left, isTestExpr)
				}
				// we ignore the right operand when not in a context of a test expression
				if isTestExpr {
					checkConditional(expr.Right, isTestExpr)
				}
				return
			}

			if isAlwaysThenable(node) ||
				(flagUnions == ChecksConditionalsOptionsFlagUnionsAll && isSometimesThenable(node)) ||
				(flagUnions == ChecksConditionalsOptionsFlagUnionsStrict && hasMatchingPromiseTypeArgument(node)) {
				reportNode(node, buildConditionalMessage(), nil)
			}
		}

		getMemberIfExists := func(
			t *checker.Type,
			memberName string,
		) *ast.Symbol {
			// TODO(port)
			// const escapedMemberName = ts.escapeLeadingUnderscores(memberName);
			symbol := checker.Type_symbol(t)
			if symbol != nil {
				symbol = symbol.Members[memberName]
			}
			if symbol != nil {
				return symbol
			}

			return checker.Checker_getPropertyOfType(ctx.TypeChecker, t, memberName)
		}

		// Synthesizing signatures for a union constraint can cause exponential intersections of callback parameters.
		var visitFunctionTypeParts func(*checker.Type, func(*checker.Type) bool) bool
		visitFunctionTypeParts = func(t *checker.Type, visit func(*checker.Type) bool) bool {
			t = checker.Checker_getReducedApparentType(ctx.TypeChecker, t)
			if utils.IsUnionType(t) {
				for _, part := range t.Types() {
					if !visitFunctionTypeParts(part, visit) {
						return false
					}
				}
				return true
			}
			return visit(t)
		}

		isVoidReturningFunctionType := func(
			node *ast.Node,
			t *checker.Type,
		) bool {
			hadVoidReturn := false
			if !visitFunctionTypeParts(t, func(part *checker.Type) bool {
				for _, sig := range utils.GetCallSignatures(ctx.TypeChecker, part) {
					returnType := checker.Checker_getReturnTypeOfSignature(ctx.TypeChecker, sig)
					// If a certain positional argument accepts both thenable and void returns,
					// a promise-returning function is valid
					if utils.IsThenableType(ctx.TypeChecker, node, returnType) {
						return false
					}

					hadVoidReturn = hadVoidReturn || utils.IsTypeFlagSet(returnType, checker.TypeFlagsVoid)
				}
				return true
			}) {
				return false
			}
			return hadVoidReturn
		}

		/**
		 * Checks `heritageType` for a member named `memberName` that returns void; reports the
		 * 'voidReturnInheritedMethod' message if found.
		 * @param nodeMember Node member that returns a Promise
		 * @param heritageType Heritage type to check against
		 * @param memberName Name of the member to check for
		 */
		checkHeritageTypeForMemberReturningVoid := func(
			nodeMember *ast.Node,
			heritageType *checker.Type,
			memberName string,
		) {
			heritageMember := getMemberIfExists(heritageType, memberName)
			if heritageMember == nil {
				return
			}
			memberType := ctx.TypeChecker.GetTypeOfSymbolAtLocation(
				heritageMember,
				nodeMember,
			)
			if !isVoidReturningFunctionType(nodeMember, memberType) {
				return
			}
			reportNode(
				nodeMember,
				buildVoidReturnInheritedMethodMessage(ctx.TypeChecker.TypeToString(heritageType)),
				localExpectationForSymbol(heritageMember, memberType),
			)
		}

		checkJSXAttribute := func(node *ast.JsxAttribute) {
			if node.Initializer == nil || node.Initializer.Kind != ast.KindJsxExpression {
				return
			}
			expressionContainer := node.Initializer.AsJsxExpression()
			expression := expressionContainer.Expression
			if expression == nil {
				return
			}
			contextualType := checker.Checker_getContextualType(ctx.TypeChecker, node.Initializer, checker.ContextFlagsNone)
			if contextualType != nil && isVoidReturningFunctionType(node.Initializer, contextualType) && returnsThenable(expression) {
				var expectation *voidExpectation
				attributesType := checker.Checker_getContextualType(ctx.TypeChecker, node.AsNode().Parent, checker.ContextFlagsNone)
				if attributesType != nil {
					propertySymbol := checker.Checker_getPropertyOfType(ctx.TypeChecker, attributesType, node.Name().Text())
					expectation = localExpectationForSymbol(propertySymbol, contextualType)
				}
				reportNode(
					expression,
					buildVoidReturnAttributeMessage(),
					expectation,
				)
			}
		}

		checkSpread := func(node *ast.Node) {
			expression := node.Expression()
			if utils.IsThenableType(ctx.TypeChecker, expression, nil) {
				spreadRange := utils.TrimNodeTextRange(ctx.SourceFile, node).WithEnd(
					utils.TrimNodeTextRange(ctx.SourceFile, expression).Pos(),
				)
				ctx.ReportDiagnostic(buildDiagnostic(expression, spreadRange, buildSpreadMessage(), nil))
			}
		}

		isThenableReturningFunctionType := func(
			node *ast.Node,
			t *checker.Type,
		) bool {
			return !visitFunctionTypeParts(t, func(t *checker.Type) bool {
				return !anySignatureIsThenableType(node, t)
			})
		}

		var checkThenableOrVoidArgument func(
			node *ast.Expression,
			t *checker.Type,
			index int,
			thenableReturnIndices *[]int,
			voidReturnIndices *[]int,
			voidReturnExpectations map[int]*voidExpectation,
			parameterDeclaration *ast.Node,
			fromContextualType bool,
		)
		checkThenableOrVoidArgument = func(
			node *ast.Expression,
			t *checker.Type,
			index int,
			thenableReturnIndices *[]int,
			voidReturnIndices *[]int,
			voidReturnExpectations map[int]*voidExpectation,
			parameterDeclaration *ast.Node,
			fromContextualType bool,
		) {
			if isThenableReturningFunctionType(node.Expression(), t) {
				(*thenableReturnIndices) = append(*thenableReturnIndices, index)
			} else if isVoidReturningFunctionType(node.Expression(), t) &&
				// If a certain argument accepts both thenable and void returns,
				// a promise-returning function is valid
				!slices.Contains(*thenableReturnIndices, index) {

				(*voidReturnIndices) = append(*voidReturnIndices, index)
				if expectation := localExpectationForDeclaration(parameterDeclaration, t); expectation != nil {
					if _, ok := voidReturnExpectations[index]; !ok || !fromContextualType {
						voidReturnExpectations[index] = expectation
					}
				}
			}
			contextualType := checker.Checker_getContextualTypeForArgumentAtIndex(ctx.TypeChecker, node, index)

			if contextualType != t {
				checkThenableOrVoidArgument(
					node,
					contextualType,
					index,
					thenableReturnIndices,
					voidReturnIndices,
					voidReturnExpectations,
					parameterDeclaration,
					true,
				)
			}
		}

		// Get the positions of arguments which are void functions (and not also
		// thenable functions). These are the candidates for the void-return check at
		// the current call site.
		// If the function parameters end with a 'rest' parameter, then we consider
		// the array type parameter (e.g. '...args:Array<SomeType>') when determining
		// if trailing arguments are candidates.
		voidFunctionArguments := func(
			node *ast.Expression,
		) ([]int, map[int]*voidExpectation) {
			if len(node.Arguments()) == 0 {
				return []int{}, nil
			}
			thenableReturnIndices := []int{}
			voidReturnIndices := []int{}
			voidReturnExpectations := map[int]*voidExpectation{}
			t := ctx.TypeChecker.GetTypeAtLocation(node.Expression())

			// We can't use checker.getResolvedSignature because it prefers an early '() => void' over a later '() => Promise<void>'
			// See https://github.com/microsoft/TypeScript/issues/48077

			utils.VisitUnionTypeParts(t, func(subType *checker.Type) bool {
				// Standard function calls and `new` have two different types of signatures
				var signatures []*checker.Signature
				if ast.IsCallExpression(node) {
					signatures = utils.GetCallSignatures(ctx.TypeChecker, subType)
				} else {
					signatures = utils.GetConstructSignatures(ctx.TypeChecker, subType)
				}
				for _, signature := range signatures {
					for index, parameter := range checker.Signature_parameters(signature) {
						if index >= len(node.Arguments()) {
							break
						}
						parameterDeclaration := parameter.ValueDeclaration
						t := ctx.TypeChecker.GetTypeOfSymbolAtLocation(parameter, node.Expression())

						// If this is a array 'rest' parameter, check all of the argument indices
						// from the current argument to the end.
						if parameterDeclaration != nil && utils.IsRestParameterDeclaration(parameterDeclaration) {
							if checker.Checker_isArrayType(ctx.TypeChecker, t) {
								// Unwrap 'Array<MaybeVoidFunction>' to 'MaybeVoidFunction',
								// so that we'll handle it in the same way as a non-rest
								// 'param: MaybeVoidFunction'
								t = checker.Checker_getTypeArguments(ctx.TypeChecker, t)[0]
								for i := index; i < len(node.Arguments()); i++ {
									checkThenableOrVoidArgument(
										node,
										t,
										i,
										&thenableReturnIndices,
										&voidReturnIndices,
										voidReturnExpectations,
										parameterDeclaration,
										false,
									)
								}
							} else if checker.IsTupleType(t) {
								// Check each type in the tuple - for example, [boolean, () => void] would
								// add the index of the second tuple parameter to 'voidReturnIndices'
								typeArgs := checker.Checker_getTypeArguments(ctx.TypeChecker, t)
								for i := index; i < len(node.Arguments()) && i-index < len(typeArgs); i++ {
									checkThenableOrVoidArgument(
										node,
										typeArgs[i-index],
										i,
										&thenableReturnIndices,
										&voidReturnIndices,
										voidReturnExpectations,
										parameterDeclaration,
										false,
									)
								}
							}
						} else {
							checkThenableOrVoidArgument(
								node,
								t,
								index,
								&thenableReturnIndices,
								&voidReturnIndices,
								voidReturnExpectations,
								parameterDeclaration,
								false,
							)
						}
					}
				}
				return true
			})

			voidReturnIndices = slices.DeleteFunc(voidReturnIndices, func(index int) bool {
				return slices.Contains(thenableReturnIndices, index)
			})
			for _, index := range thenableReturnIndices {
				delete(voidReturnExpectations, index)
			}

			return voidReturnIndices, voidReturnExpectations
		}

		isPromiseFinallyMethod := func(node *ast.Node) bool {
			callee := ast.SkipParentheses(node.Expression())
			if !ast.IsAccessExpression(callee) || (callee != node.Expression() && ast.IsOptionalChain(callee)) {
				return false
			}
			name, ok := utils.GetStaticMemberAccessValue(ctx.TypeChecker, callee)
			return ok && name == "finally" &&
				utils.IsPromiseLike(ctx.Program, ctx.TypeChecker, utils.GetConstrainedTypeAtLocation(ctx.TypeChecker, callee.Expression()))
		}

		checkArguments := func(
			node *ast.Expression,
		) {
			if ast.IsCallExpression(node) && isPromiseFinallyMethod(node) {
				return
			}

			voidArgs, expectations := voidFunctionArguments(node)
			if len(voidArgs) == 0 {
				return
			}

			for index, argument := range node.Arguments() {
				if !slices.Contains(voidArgs, index) {
					continue
				}
				if returnsThenable(argument) {
					reportNode(argument, buildVoidReturnArgumentMessage(), expectations[index])
				}
			}
		}

		checkClassLikeOrInterfaceNode := func(
			node *ast.Node,
		) {
			heritageClauses := utils.GetHeritageClauses(node)
			if heritageClauses == nil || len(heritageClauses.Nodes) == 0 {
				return
			}

			var heritageTypes []*checker.Type

			for _, nodeMember := range node.Members() {
				if nodeMember.Name() == nil {
					// Call/construct/index signatures don't have names. TS allows call signatures to mismatch,
					// and construct signatures can't be async.
					// TODO - Once we're able to use `checker.isTypeAssignableTo` (v8), we can check an index
					// signature here against its compatible index signatures in `heritageTypes`
					continue
				}
				if !(ast.IsIdentifier(nodeMember.Name()) || ast.IsPrivateIdentifier(nodeMember.Name()) || ast.IsStringLiteral(nodeMember.Name()) || ast.IsNumericLiteral(nodeMember.Name()) || ast.IsBigIntLiteral(nodeMember.Name())) {
					continue
				}
				memberName := nodeMember.Name().Text()
				if ast.IsStatic(nodeMember) {
					continue
				}
				if !returnsThenable(nodeMember) {
					continue
				}
				if heritageTypes == nil {
					heritageTypes = utils.Flatten(utils.Map(heritageClauses.Nodes, func(h *ast.Node) []*checker.Type {
						return utils.Map(h.AsHeritageClause().Types.Nodes, func(n *ast.Node) *checker.Type {
							return ctx.TypeChecker.GetTypeAtLocation(n)
						})
					}))
				}
				for _, heritageType := range heritageTypes {
					checkHeritageTypeForMemberReturningVoid(
						nodeMember,
						heritageType,
						memberName,
					)
				}
			}
		}

		localPropertyExpectation := func(propertyNode *ast.Node, t *checker.Type) *voidExpectation {
			if propertyNode.Name() == nil || !ast.IsObjectLiteralExpression(propertyNode.Parent) {
				return nil
			}
			objType := checker.Checker_getContextualType(ctx.TypeChecker, propertyNode.Parent, checker.ContextFlagsNone)
			if objType == nil {
				return nil
			}
			propertySymbol := checker.Checker_getPropertyOfType(ctx.TypeChecker, objType, propertyNode.Name().Text())
			return localExpectationForSymbol(propertySymbol, t)
		}

		checkProperty := func(node *ast.Node) {
			if ast.IsPropertyAssignment(node) {
				property := node.AsPropertyAssignment()
				contextualType := checker.Checker_getContextualType(ctx.TypeChecker, property.Initializer, checker.ContextFlagsNone)

				if contextualType != nil && isVoidReturningFunctionType(
					property.Initializer,
					contextualType,
				) && returnsThenable(property.Initializer) {
					reportNode(
						property.Initializer,
						buildVoidReturnPropertyMessage(),
						localPropertyExpectation(node, contextualType),
					)
				}
			} else if ast.IsShorthandPropertyAssignment(node) {
				contextualType := checker.Checker_getContextualType(ctx.TypeChecker, node.Name(), checker.ContextFlagsNone)
				if contextualType != nil &&
					isVoidReturningFunctionType(node.Name(), contextualType) &&
					returnsThenable(node.Name()) {
					reportNode(
						node.Name(),
						buildVoidReturnPropertyMessage(),
						localPropertyExpectation(node, contextualType),
					)
				}
			} else if ast.IsMethodDeclaration(node) {
				if ast.IsComputedPropertyName(node.Name()) {
					return
				}
				obj := node.Parent

				// Below condition isn't satisfied unless something goes wrong,
				// but is needed for type checking.
				// 'node' does not include class method declaration so 'obj' is
				// always an object literal expression, but after converting 'node'
				// to TypeScript AST, its type includes MethodDeclaration which
				// does include the case of class method declaration.
				if !ast.IsObjectLiteralExpression(obj) {
					return
				}

				if !returnsThenable(node) {
					return
				}
				objType := checker.Checker_getContextualType(ctx.TypeChecker, obj, checker.ContextFlagsNone)
				if objType == nil {
					return
				}
				var propertySymbol *ast.Symbol
				for _, part := range utils.UnionTypeParts(objType) {
					propertySymbol = checker.Checker_getPropertyOfType(ctx.TypeChecker, part, node.Name().Text())
					if propertySymbol != nil {
						break
					}
				}
				if propertySymbol == nil {
					return
				}

				contextualType := ctx.TypeChecker.GetTypeOfSymbolAtLocation(
					propertySymbol,
					node.Name(),
				)

				if isVoidReturningFunctionType(node.Name(), contextualType) {
					reportNode(
						node,
						buildVoidReturnPropertyMessage(),
						localExpectationForSymbol(propertySymbol, contextualType),
					)
				}
			}
		}

		/**
		 * A syntactic check to see if an annotated type is maybe a function type.
		 * This is a perf optimization to help avoid requesting types where possible
		 */
		isPossiblyFunctionType := func(node *ast.Node) bool {
			switch node.Kind {
			case ast.KindConditionalType,
				ast.KindConstructorType,
				ast.KindFunctionType,
				ast.KindImportType,
				ast.KindIndexedAccessType,
				ast.KindInferType,
				ast.KindIntersectionType,
				ast.KindQualifiedName,
				ast.KindThisType,
				ast.KindTypeOperator,
				ast.KindTypeQuery,
				ast.KindTypeReference,
				ast.KindUnionType:
				return true

			case ast.KindTypeLiteral:
				return utils.Some(node.AsTypeLiteralNode().Members.Nodes, func(member *ast.Node) bool {
					return member.Kind == ast.KindCallSignature || member.Kind == ast.KindConstructSignature
				})

			case ast.KindAbstractKeyword,
				ast.KindAnyKeyword,
				ast.KindArrayType,
				ast.KindAsyncKeyword,
				ast.KindBigIntKeyword,
				ast.KindBooleanKeyword,
				ast.KindDeclareKeyword,
				ast.KindExportKeyword,
				ast.KindIntrinsicKeyword,
				ast.KindLiteralType,
				ast.KindMappedType,
				ast.KindNamedTupleMember,
				ast.KindNeverKeyword,
				ast.KindNullKeyword,
				ast.KindNumberKeyword,
				ast.KindObjectKeyword,
				ast.KindOptionalType,
				ast.KindPrivateKeyword,
				ast.KindProtectedKeyword,
				ast.KindPublicKeyword,
				ast.KindReadonlyKeyword,
				ast.KindRestType,
				ast.KindStaticKeyword,
				ast.KindStringKeyword,
				ast.KindSymbolKeyword,
				ast.KindTemplateLiteralType,
				ast.KindTupleType,
				ast.KindTypePredicate,
				ast.KindUndefinedKeyword,
				ast.KindUnknownKeyword,
				ast.KindVoidKeyword:
				return false
			}
			return false
		}

		checkReturnStatement := func(node *ast.ReturnStatement) {
			if node.Expression == nil {
				return
			}

			// syntactically ignore some known-good cases to avoid touching type info
			functionNode := (func() *ast.Node {
				current := node.Parent
				for current != nil && !ast.IsFunctionLike(current) {
					current = current.Parent
				}
				return current
			})()

			if functionNode != nil && functionNode.Type() != nil && !isPossiblyFunctionType(functionNode.Type()) {
				return
			}

			contextualType := checker.Checker_getContextualType(ctx.TypeChecker, node.Expression, checker.ContextFlagsNone)
			if contextualType != nil &&
				isVoidReturningFunctionType(
					node.Expression,
					contextualType,
				) && returnsThenable(node.Expression) {
				var expectation *voidExpectation
				if functionNode != nil && functionNode.Type() != nil {
					expectation = &voidExpectation{declaration: functionNode, t: contextualType}
				} else if functionNode != nil {
					// The enclosing function may have no contextual type of its own, e.g. a
					// getter whose type comes from its paired setter's parameter.
					if functionType := checker.Checker_getContextualType(ctx.TypeChecker, functionNode, checker.ContextFlagsNone); functionType != nil {
						for _, signature := range utils.GetCallSignatures(ctx.TypeChecker, functionType) {
							if expectation = localExpectationForDeclaration(checker.Signature_declaration(signature), contextualType); expectation != nil {
								break
							}
						}
					}
				}
				reportNode(node.Expression, buildVoidReturnReturnValueMessage(), expectation)
			}
		}

		checkAssignment := func(node *ast.BinaryExpression) {
			varType := ctx.TypeChecker.GetTypeAtLocation(node.Left)
			if !isVoidReturningFunctionType(node.Left, varType) {
				return
			}

			if returnsThenable(node.Right) {
				symbol := ctx.TypeChecker.GetSymbolAtLocation(node.Left)
				if symbol == nil && node.Left.Name() != nil {
					symbol = ctx.TypeChecker.GetSymbolAtLocation(node.Left.Name())
				}
				reportNode(
					node.Right,
					buildVoidReturnVariableMessage(),
					localExpectationForSymbol(symbol, varType),
				)
			}
		}

		hasDisposeMemberMatching := func(
			node *ast.Node,
			t *checker.Type,
			matches func(node *ast.Node, t *checker.Type) bool,
		) bool {
			for _, part := range utils.UnionTypeParts(checker.Checker_getApparentType(ctx.TypeChecker, t)) {
				symbol := utils.GetWellKnownSymbolPropertyOfType(part, "dispose", ctx.TypeChecker)
				if symbol != nil && matches(node, ctx.TypeChecker.GetTypeOfSymbolAtLocation(symbol, node)) {
					return true
				}
			}
			return false
		}

		checkVariableDeclaration := func(node *ast.VariableDeclaration) {
			if node.Initializer == nil {
				return
			}

			initializerDisposeReturnsThenable := func() bool {
				return hasDisposeMemberMatching(
					node.Initializer,
					ctx.TypeChecker.GetTypeAtLocation(node.Initializer),
					isThenableReturningFunctionType,
				)
			}

			if ast.IsVarUsing(node.AsNode()) && initializerDisposeReturnsThenable() {
				reportNode(node.Initializer, buildVoidReturnVariableMessage(), nil)
			}

			if node.Type == nil {
				return
			}

			varType := ctx.TypeChecker.GetTypeAtLocation(node.Name())
			if hasDisposeMemberMatching(node.Name(), varType, isVoidReturningFunctionType) &&
				initializerDisposeReturnsThenable() {
				reportNode(
					node.Initializer,
					buildVoidReturnVariableMessage(),
					&voidExpectation{declaration: node.AsNode(), t: varType},
				)
			}

			// syntactically ignore some known-good cases to avoid touching type info
			if !isPossiblyFunctionType(node.Type) {
				return
			}

			if !isVoidReturningFunctionType(node.Initializer, varType) {
				return
			}

			if returnsThenable(node.Initializer) {
				reportNode(
					node.Initializer,
					buildVoidReturnVariableMessage(),
					&voidExpectation{declaration: node.AsNode(), t: varType},
				)
			}
		}

		listeners := rule.RuleListeners{
			ast.KindBinaryExpression: func(node *ast.Node) {
				if checksConditionals && ast.IsLogicalOrCoalescingBinaryExpression(node) {
					checkConditional(node, false)
				}

				if checksVoidReturn && checksVoidReturnOpts != nil && checksVoidReturnOpts.Variables && ast.IsAssignmentExpression(node, false) {
					checkAssignment(node.AsBinaryExpression())
				}
			},
		}
		if checksConditionals {
			listeners[ast.KindPropertyAccessExpression] = checkArrayPredicates
			listeners[ast.KindElementAccessExpression] = checkArrayPredicates

			listeners[ast.KindPrefixUnaryExpression] = func(node *ast.Node) {
				expr := node.AsPrefixUnaryExpression()
				if expr.Operator == ast.KindExclamationToken {
					checkConditional(expr.Operand, true)
				}
			}

			listeners[ast.KindConditionalExpression] = func(node *ast.Node) { checkConditional(node.AsConditionalExpression().Condition, true) }
			listeners[ast.KindForStatement] = func(node *ast.Node) { checkConditional(node.AsForStatement().Condition, true) }
			listeners[ast.KindDoStatement] = func(node *ast.Node) { checkConditional(node.Expression(), true) }
			listeners[ast.KindWhileStatement] = func(node *ast.Node) { checkConditional(node.Expression(), true) }
			listeners[ast.KindIfStatement] = func(node *ast.Node) { checkConditional(node.Expression(), true) }
		}

		if checksVoidReturn && checksVoidReturnOpts != nil {
			if checksVoidReturnOpts.Arguments {
				listeners[ast.KindCallExpression] = checkArguments
				listeners[ast.KindNewExpression] = checkArguments
			}
			if checksVoidReturnOpts.Attributes {
				listeners[ast.KindJsxAttribute] = func(node *ast.Node) { checkJSXAttribute(node.AsJsxAttribute()) }
			}
			if checksVoidReturnOpts.InheritedMethods {
				listeners[ast.KindClassDeclaration] = checkClassLikeOrInterfaceNode
				listeners[ast.KindClassExpression] = checkClassLikeOrInterfaceNode
				listeners[ast.KindInterfaceDeclaration] = checkClassLikeOrInterfaceNode
			}
			if checksVoidReturnOpts.Properties {
				listeners[ast.KindPropertyAssignment] = checkProperty
				listeners[ast.KindMethodDeclaration] = checkProperty
				listeners[ast.KindShorthandPropertyAssignment] = checkProperty
			}
			if checksVoidReturnOpts.Returns {
				listeners[ast.KindReturnStatement] = func(node *ast.Node) { checkReturnStatement(node.AsReturnStatement()) }
			}
			if checksVoidReturnOpts.Variables {
				listeners[ast.KindVariableDeclaration] = func(node *ast.Node) { checkVariableDeclaration(node.AsVariableDeclaration()) }
			}

		}
		if opts.ChecksSpreads {
			listeners[ast.KindSpreadElement] = checkSpread
			listeners[ast.KindSpreadAssignment] = checkSpread
		}

		return listeners

	},
}
