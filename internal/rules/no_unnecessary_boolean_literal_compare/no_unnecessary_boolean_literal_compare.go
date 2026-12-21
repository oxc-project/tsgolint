package no_unnecessary_boolean_literal_compare

import (
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/microsoft/TypeScript/tsc/shim/ast"
	"github.com/microsoft/TypeScript/tsc/shim/checker"
	"github.com/microsoft/TypeScript/tsc/shim/core"
	"github.com/microsoft/TypeScript/tsc/shim/scanner"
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

type booleanTypeKind uint8

const (
	booleanTypeNone booleanTypeKind = iota
	booleanTypeBoolean
	booleanTypeNullableBoolean
)

// classifyBooleanType reports whether t (expanding unions and resolving
// constrained type parameters) contains only boolean types, only boolean and
// nullish types, or other types.
func classifyBooleanType(typeChecker *checker.Checker, t *checker.Type) booleanTypeKind {
	hasBoolean := false
	hasNullish := false

	for _, part := range utils.UnionTypeParts(t) {
		constraintType, _ := utils.GetConstraintInfo(typeChecker, part)
		if constraintType == nil {
			return booleanTypeNone
		}
		for _, resolved := range utils.UnionTypeParts(constraintType) {
			switch {
			case isBooleanType(resolved):
				hasBoolean = true
			case utils.IsTypeFlagSet(resolved, checker.TypeFlagsUndefined|checker.TypeFlagsNull):
				hasNullish = true
			case utils.IsTypeFlagSet(resolved, checker.TypeFlagsNever):
			default:
				return booleanTypeNone
			}
		}
	}

	if !hasBoolean {
		return booleanTypeNone
	}
	if hasNullish {
		return booleanTypeNullableBoolean
	}
	return booleanTypeBoolean
}

func isAtStartOfExpressionStatement(sourceFile *ast.SourceFile, node *ast.Node) bool {
	start := utils.TrimNodeTextRange(sourceFile, node).Pos()
	for ancestor := node.Parent; ancestor != nil && utils.TrimNodeTextRange(sourceFile, ancestor).Pos() == start; ancestor = ancestor.Parent {
		if ast.IsExpressionStatement(ancestor) {
			return true
		}
	}
	return false
}

func needsParenthesesAtStartOfExpression(sourceFile *ast.SourceFile, mutatedNode, expr *ast.Node) bool {
	s := scanner.GetScannerForSourceFile(sourceFile, expr.Pos())
	firstToken := s.Token()
	if utils.IsStartOfArrowFunctionBodyNeedingParentheses(sourceFile, mutatedNode, firstToken) {
		return true
	}
	switch firstToken {
	case ast.KindOpenBraceToken, ast.KindClassKeyword, ast.KindFunctionKeyword, ast.KindAtToken:
		return isAtStartOfExpressionStatement(sourceFile, mutatedNode)
	case ast.KindAsyncKeyword:
		return s.Scan() == ast.KindFunctionKeyword && !s.HasPrecedingLineBreak() && isAtStartOfExpressionStatement(sourceFile, mutatedNode)
	case ast.KindLetKeyword:
		return s.Scan() == ast.KindOpenBracketToken && isAtStartOfExpressionStatement(sourceFile, mutatedNode)
	}
	return false
}

func containsUnparenthesizedInOperator(node *ast.Node) bool {
	switch node.Kind {
	case ast.KindBinaryExpression:
		bin := node.AsBinaryExpression()
		return bin.OperatorToken.Kind == ast.KindInKeyword ||
			containsUnparenthesizedInOperator(bin.Left) ||
			containsUnparenthesizedInOperator(bin.Right)
	case ast.KindAsExpression, ast.KindSatisfiesExpression:
		return containsUnparenthesizedInOperator(node.Expression())
	}
	return false
}

func needsParenthesesForParent(sourceFile *ast.SourceFile, mutatedNode, expr *ast.Node) bool {
	if mutatedNode.Flags&ast.NodeFlagsDisallowInContext != 0 && containsUnparenthesizedInOperator(expr) {
		return true
	}

	if needsParenthesesAtStartOfExpression(sourceFile, mutatedNode, expr) {
		return true
	}

	parent := mutatedNode.Parent
	exprPrec := ast.GetExpressionPrecedence(expr)
	switch parent.Kind {
	case ast.KindBinaryExpression,
		ast.KindAsExpression,
		ast.KindSatisfiesExpression:
		return exprPrec <= ast.GetExpressionPrecedence(parent)
	case ast.KindPrefixUnaryExpression,
		ast.KindTypeOfExpression,
		ast.KindVoidExpression,
		ast.KindDeleteExpression,
		ast.KindAwaitExpression,
		ast.KindTypeAssertionExpression:
		return exprPrec < ast.GetExpressionPrecedence(parent)
	}
	return false
}

func startsWithASIHazard(text string) bool {
	switch text[0] {
	case '(', '[', '+', '-', '/', '`', '<':
		return true
	}
	return false
}

// A leading token like `(`, `[`, `+`, `-`, `/`, template backtick, or `<` can
// continue the previous statement across a newline. Only insert a separator
// between sibling statements; inserting one inside an unbraced if/loop body
// would turn that body into an empty statement.
func needsPrecedingSemicolon(sourceFile *ast.SourceFile, node *ast.Node) bool {
	start := utils.TrimNodeTextRange(sourceFile, node).Pos()
	for statement := node; statement != nil && utils.TrimNodeTextRange(sourceFile, statement).Pos() == start; statement = statement.Parent {
		if !ast.IsExpressionStatement(statement) {
			continue
		}
		if statement.Parent == nil || !statement.Parent.CanHaveStatements() {
			return false
		}
		statements := statement.Parent.Statements()
		index, found := slices.BinarySearchFunc(statements, statement, func(a, b *ast.Node) int {
			return a.Pos() - b.Pos()
		})
		if !found || index == 0 {
			return false
		}
		previous := statements[index-1]
		return previous.End() > previous.Pos() && sourceFile.Text()[previous.End()-1] != ';'
	}
	return false
}

func ensureLeadingTokenSeparation(sourceFile *ast.SourceFile, mutatedNode *ast.Node, replacement string) string {
	sourceText := sourceFile.Text()
	mutatedStart := utils.TrimNodeTextRange(sourceFile, mutatedNode).Pos()
	if mutatedStart > 0 {
		prevRune, _ := utf8.DecodeLastRuneInString(sourceText[:mutatedStart])
		firstRune, _ := utf8.DecodeRuneInString(replacement)
		if (scanner.IsIdentifierPart(prevRune) && (scanner.IsIdentifierPart(firstRune) || firstRune == '\\')) ||
			(prevRune == '/' && firstRune == '/') ||
			(prevRune == '<' && strings.HasPrefix(replacement, "!--")) {
			return " " + replacement
		}
	}
	return replacement
}

func ensureTrailingTokenSeparation(sourceFile *ast.SourceFile, mutatedNode *ast.Node, replacement string) string {
	sourceText := sourceFile.Text()
	mutatedEnd := mutatedNode.End()
	if mutatedEnd < len(sourceText) {
		lastRune, _ := utf8.DecodeLastRuneInString(replacement)
		nextRune, _ := utf8.DecodeRuneInString(sourceText[mutatedEnd:])
		if scanner.IsIdentifierPart(lastRune) && scanner.IsIdentifierPart(nextRune) {
			return replacement + " "
		}
	}
	return replacement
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

			switch classifyBooleanType(ctx.TypeChecker, ctx.TypeChecker.GetTypeAtLocation(res.expression)) {
			case booleanTypeBoolean:
				return res, true
			case booleanTypeNullableBoolean:
				res.expressionIsNullableBoolean = true
				return res, true
			default:
				return res, false
			}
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

					exprRange := utils.TrimNodeTextRange(ctx.SourceFile, comparison.expression)
					exprText := ctx.SourceFile.Text()[exprRange.Pos():exprRange.End()]
					isStandaloneExpressionStatement := ast.IsExpressionStatement(mutatedNode.Parent)
					negateResult := shouldNegate == isUnaryNegation

					if comparison.expressionIsNullableBoolean && comparison.literalBooleanInComparison &&
						!negateResult && !isConditionalTest(mutatedNode) {
						text := exprText
						if !utils.IsStrongPrecedenceNode(comparison.expression) {
							text = "(" + text + ")"
						}
						// Coercion preserves both the boolean result and TypeScript's narrowing.
						replacement := "(!!" + text + ")"
						if isStandaloneExpressionStatement {
							replacement = "!!" + text
						} else if needsPrecedingSemicolon(ctx.SourceFile, mutatedNode) {
							replacement = ";" + replacement
						}
						return []rule.RuleFix{rule.RuleFixReplace(ctx.SourceFile, mutatedNode, replacement)}
					}

					if comparison.expressionIsNullableBoolean && !comparison.literalBooleanInComparison {
						if negateResult {
							return []rule.RuleFix{rule.RuleFixReplace(ctx.SourceFile, mutatedNode, "!("+exprText+" ?? true)")}
						}
						var replacement string
						if isStandaloneExpressionStatement && !needsParenthesesAtStartOfExpression(ctx.SourceFile, mutatedNode, comparison.expression) {
							replacement = exprText + " ?? true"
						} else {
							replacement = "(" + exprText + " ?? true)"
						}
						if startsWithASIHazard(replacement) && needsPrecedingSemicolon(ctx.SourceFile, mutatedNode) {
							replacement = ";" + replacement
						}
						replacement = ensureLeadingTokenSeparation(ctx.SourceFile, mutatedNode, replacement)
						return []rule.RuleFix{rule.RuleFixReplace(ctx.SourceFile, mutatedNode, replacement)}
					}

					if negateResult {
						if !utils.IsStrongPrecedenceNode(comparison.expression) {
							return []rule.RuleFix{rule.RuleFixReplace(ctx.SourceFile, mutatedNode, "!("+exprText+")")}
						}
						return []rule.RuleFix{
							rule.RuleFixReplace(ctx.SourceFile, mutatedNode, ensureTrailingTokenSeparation(ctx.SourceFile, mutatedNode, exprText)),
							rule.RuleFixInsertBefore(ctx.SourceFile, mutatedNode, "!"),
						}
					}

					replacement := exprText
					if needsParenthesesForParent(ctx.SourceFile, mutatedNode, comparison.expression) {
						replacement = "(" + replacement + ")"
					}
					if startsWithASIHazard(replacement) && needsPrecedingSemicolon(ctx.SourceFile, mutatedNode) {
						replacement = ";" + replacement
					}
					replacement = ensureLeadingTokenSeparation(ctx.SourceFile, mutatedNode, replacement)
					replacement = ensureTrailingTokenSeparation(ctx.SourceFile, mutatedNode, replacement)
					return []rule.RuleFix{rule.RuleFixReplace(ctx.SourceFile, mutatedNode, replacement)}
				})
			},
		}
	},
}
