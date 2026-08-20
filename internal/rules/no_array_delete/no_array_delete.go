package no_array_delete

import (
	"slices"
	"strings"

	"github.com/microsoft/TypeScript/tsc/shim/ast"
	"github.com/microsoft/TypeScript/tsc/shim/checker"
	"github.com/microsoft/TypeScript/tsc/shim/core"
	"github.com/microsoft/TypeScript/tsc/shim/scanner"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

func buildNoArrayDeleteMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "noArrayDelete",
		Description: "Using the `delete` operator with an array expression is unsafe.",
	}
}
func buildUseSpliceMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "useSplice",
		Description: "Use `array.splice()` instead.",
	}
}

func isUnderlyingTypeArray(typeChecker *checker.Checker, t *checker.Type) bool {
	if utils.IsTypeFlagSet(t, checker.TypeFlagsUnion) {
		for _, member := range t.Types() {
			if !isUnderlyingTypeArray(typeChecker, member) {
				return false
			}
		}
		return true
	}

	if utils.IsTypeFlagSet(t, checker.TypeFlagsIntersection) {
		for _, member := range t.Types() {
			if isUnderlyingTypeArray(typeChecker, member) {
				return true
			}
		}
		return false
	}

	return checker.Checker_isArrayOrTupleType(typeChecker, t)
}

// isArrayIndexString reports whether s is a canonical ECMAScript array index
// (an integer in [0, 2^32 - 2] with no leading zeros or sign).
func isArrayIndexString(s string) bool {
	if len(s) == 0 || len(s) > 10 {
		return false
	}
	if len(s) > 1 && s[0] == '0' {
		return false
	}
	var n uint64
	for i := range len(s) {
		ch := s[i]
		if ch < '0' || ch > '9' {
			return false
		}
		n = n*10 + uint64(ch-'0')
	}
	return n < 0xffffffff
}

func isAllDigits(s string) bool {
	for i := range len(s) {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func canBeArrayIndexKey(t *checker.Type) bool {
	flags := checker.Type_flags(t)

	if flags&checker.TypeFlagsUnion != 0 {
		for _, member := range t.Types() {
			if canBeArrayIndexKey(member) {
				return true
			}
		}
		return false
	}

	if flags&checker.TypeFlagsIntersection != 0 {
		for _, member := range t.Types() {
			if !canBeArrayIndexKey(member) {
				return false
			}
		}
		return true
	}

	switch {
	case flags&checker.TypeFlagsStringLiteral != 0:
		s, ok := t.AsLiteralType().Value().(string)
		return ok && isArrayIndexString(s)
	case flags&checker.TypeFlagsBigIntLiteral != 0:
		return isArrayIndexString(strings.TrimSuffix(t.AsLiteralType().String(), "n"))
	case flags&checker.TypeFlagsTemplateLiteral != 0:
		tpl := t.AsTemplateLiteralType()
		texts := tpl.Texts()
		minLen := 0
		for _, text := range texts {
			if !isAllDigits(text) {
				return false
			}
			minLen += len(text)
		}
		for _, member := range tpl.Types() {
			if utils.IsTypeFlagSet(member, checker.TypeFlagsNumberLike|checker.TypeFlagsBigIntLike) {
				minLen++
			}
		}
		if minLen > 10 {
			return false
		}
		if strings.HasPrefix(texts[0], "0") && minLen > 1 {
			return false
		}
		if len(texts[0]) == 10 && !isArrayIndexString(texts[0]) {
			return false
		}
		return true
	case flags&(checker.TypeFlagsESSymbolLike|checker.TypeFlagsBooleanLike|checker.TypeFlagsNullable|checker.TypeFlagsVoid|checker.TypeFlagsNever) != 0:
		return false
	default:
		return true
	}
}

func hasCallableSplice(typeChecker *checker.Checker, t *checker.Type, location *ast.Node) bool {
	spliceProp := checker.Checker_getPropertyOfType(typeChecker, t, "splice")
	if spliceProp == nil {
		return false
	}
	spliceType := typeChecker.GetTypeOfSymbolAtLocation(spliceProp, location)
	return len(checker.Checker_getSignaturesOfType(typeChecker, spliceType, checker.SignatureKindCall)) > 0
}

// Removing `delete` at the start of an expression statement can expose a token
// such as `(` or `[` that continues the previous statement across a newline.
// Only insert a separator between sibling statements; inserting one inside an
// unbraced if/loop body would turn that body into an empty statement.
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

func isStartOfExportDefaultNeedingParentheses(sourceFile *ast.SourceFile, node *ast.Node, statementStartToken ast.Kind) bool {
	if statementStartToken != ast.KindClassKeyword && statementStartToken != ast.KindFunctionKeyword {
		return false
	}
	start := utils.TrimNodeTextRange(sourceFile, node).Pos()
	for current := node; current.Parent != nil; current = current.Parent {
		parent := current.Parent
		if ast.IsExportAssignment(parent) && !parent.AsExportAssignment().IsExportEquals && parent.AsExportAssignment().Expression == current {
			return true
		}
		if utils.TrimNodeTextRange(sourceFile, parent).Pos() != start {
			return false
		}
	}
	return false
}

// Removing `delete` before a line break in `return`/`throw`/`yield` exposes
// `[no LineTerminator here]` ASI or a syntax error unless parenthesized on the
// keyword's line.
func needsLineBreakParentheses(sourceFile *ast.SourceFile, node *ast.Node, deleteTokenEnd int, arg *ast.Node) bool {
	argStart := utils.TrimNodeTextRange(sourceFile, arg).Pos()
	if !strings.ContainsAny(sourceFile.Text()[deleteTokenEnd:argStart], "\r\n\u2028\u2029") {
		return false
	}
	start := utils.TrimNodeTextRange(sourceFile, node).Pos()
	for current := node; current.Parent != nil; current = current.Parent {
		parent := current.Parent
		switch parent.Kind {
		case ast.KindReturnStatement:
			return parent.AsReturnStatement().Expression == current
		case ast.KindThrowStatement:
			return parent.AsThrowStatement().Expression == current
		case ast.KindYieldExpression:
			return parent.AsYieldExpression().Expression == current
		}
		if utils.TrimNodeTextRange(sourceFile, parent).Pos() != start {
			return false
		}
	}
	return false
}

var NoArrayDeleteRule = rule.Rule{
	Name: "no-array-delete",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		return rule.RuleListeners{
			ast.KindDeleteExpression: func(node *ast.Node) {
				deleteExpression := ast.SkipParentheses(node.AsDeleteExpression().Expression)

				if !ast.IsElementAccessExpression(deleteExpression) {
					return
				}

				expression := deleteExpression.AsElementAccessExpression()
				argType := utils.GetConstrainedTypeAtLocation(ctx.TypeChecker, expression.Expression)

				if !isUnderlyingTypeArray(ctx.TypeChecker, argType) {
					return
				}

				keyType := utils.GetConstrainedTypeAtLocation(ctx.TypeChecker, expression.ArgumentExpression)
				if !canBeArrayIndexKey(keyType) {
					return
				}

				deleteTokenRange := scanner.GetRangeOfTokenAtPosition(ctx.SourceFile, node.Pos())
				arrayExprRange := utils.TrimNodeTextRange(ctx.SourceFile, expression.Expression)

				diagnostic := rule.RuleDiagnostic{
					Range:   deleteTokenRange,
					Message: buildNoArrayDeleteMessage(),
					LabeledRanges: []rule.RuleLabeledRange{
						{Label: "This expression evaluates to an array.", Range: arrayExprRange},
					},
				}

				if !checker.Checker_isTypeAssignableTo(ctx.TypeChecker, keyType, checker.Checker_numberType(ctx.TypeChecker)) ||
					!hasCallableSplice(ctx.TypeChecker, argType, expression.Expression) {
					ctx.ReportDiagnostic(diagnostic)
					return
				}

				ctx.ReportDiagnosticWithSuggestions(diagnostic, func() []rule.RuleSuggestion {
					argumentRange := utils.TrimNodeTextRange(ctx.SourceFile, expression.ArgumentExpression)

					var leftBracketTokenRange core.TextRange
					leftBracketReplacement := ".splice("
					if expression.QuestionDotToken != nil {
						leftBracketTokenRange = scanner.GetRangeOfTokenAtPosition(ctx.SourceFile, expression.QuestionDotToken.End())
						leftBracketReplacement = "splice("
					} else {
						leftBracketTokenRange = scanner.GetRangeOfTokenAtPosition(ctx.SourceFile, arrayExprRange.End())
					}

					rightBracketTokenRange := scanner.GetRangeOfTokenAtPosition(ctx.SourceFile, argumentRange.End())
					rightBracketReplacement := ", 1)"

					if ast.IsBinaryExpression(expression.ArgumentExpression) &&
						expression.ArgumentExpression.AsBinaryExpression().OperatorToken.Kind == ast.KindCommaToken {
						leftBracketReplacement += "("
						rightBracketReplacement = ")" + rightBracketReplacement
					}

					arg := node.AsDeleteExpression().Expression
					s := scanner.GetScannerForSourceFile(ctx.SourceFile, arg.Pos())
					firstToken := s.Token()
					statementStartToken := firstToken
					if firstToken == ast.KindAsyncKeyword && s.Scan() == ast.KindFunctionKeyword && !s.HasPrecedingLineBreak() {
						statementStartToken = ast.KindFunctionKeyword
					}

					wrapInParens := utils.IsStartOfArrowFunctionBodyNeedingParentheses(ctx.SourceFile, node, firstToken) ||
						utils.IsStartOfExpressionStatementNeedingParentheses(ctx.SourceFile, node, statementStartToken) ||
						isStartOfExportDefaultNeedingParentheses(ctx.SourceFile, node, statementStartToken)
					if wrapInParens {
						firstToken = ast.KindOpenParenToken
					}

					deleteReplacement := ""
					lineBreakParens := false
					switch firstToken {
					case ast.KindOpenParenToken, ast.KindOpenBracketToken,
						ast.KindSlashToken, ast.KindSlashEqualsToken,
						ast.KindNoSubstitutionTemplateLiteral, ast.KindTemplateHead:
						if needsPrecedingSemicolon(ctx.SourceFile, node) {
							deleteReplacement = ";"
						}
					}
					if !wrapInParens && needsLineBreakParentheses(ctx.SourceFile, node, deleteTokenRange.End(), arg) {
						lineBreakParens = true
						deleteReplacement = "("
					}

					if wrapInParens {
						rightBracketReplacement += ")"
					}

					fixes := make([]rule.RuleFix, 0, 4)
					fixes = append(fixes, rule.RuleFixReplaceRange(deleteTokenRange, deleteReplacement))
					if wrapInParens {
						fixes = append(fixes, rule.RuleFixInsertBefore(ctx.SourceFile, arg, "("))
					}
					fixes = append(fixes,
						rule.RuleFixReplaceRange(leftBracketTokenRange, leftBracketReplacement),
						rule.RuleFixReplaceRange(rightBracketTokenRange, rightBracketReplacement),
					)
					if lineBreakParens {
						fixes = append(fixes, rule.RuleFixInsertAfter(arg, ")"))
					}

					return []rule.RuleSuggestion{{
						Message:  buildUseSpliceMessage(),
						FixesArr: fixes,
					}}
				})
			},
		}
	},
}
