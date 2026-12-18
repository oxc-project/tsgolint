package no_unnecessary_template_expression

import (
	"strings"
	"unicode/utf8"

	"github.com/microsoft/TypeScript/tsc/shim/ast"
	"github.com/microsoft/TypeScript/tsc/shim/checker"
	"github.com/microsoft/TypeScript/tsc/shim/core"
	"github.com/microsoft/TypeScript/tsc/shim/jsnum"
	"github.com/microsoft/TypeScript/tsc/shim/scanner"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

func buildNoUnnecessaryTemplateExpressionMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "noUnnecessaryTemplateExpression",
		Description: "Template literal expression is unnecessary and can be simplified.",
	}
}

func buildSuggestRemoveMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "suggestRemove",
		Description: "Remove the template literal.",
	}
}

func isUnderlyingTypeString(t *checker.Type) bool {
	return utils.Every(utils.UnionTypeParts(t), func(t *checker.Type) bool {
		return utils.Some(utils.IntersectionTypeParts(t), func(t *checker.Type) bool {
			return utils.IsTypeFlagSet(t, checker.TypeFlagsStringLike)
		})
	})
}

func isAnyLiteral(node *ast.Node) bool {
	return ast.IsLiteralExpression(node) || ast.IsBooleanLiteral(node) || node.Kind == ast.KindNullKeyword
}

func isFixableIdentifier(node *ast.Node) bool {
	if ast.IsIdentifier(node) {
		name := node.AsIdentifier().Text
		return name == "undefined" || name == "Infinity" || name == "NaN"
	}
	return node.Kind == ast.KindUndefinedKeyword
}

func startsWithNewline(str string) bool {
	return strings.HasPrefix(str, "\n") || strings.HasPrefix(str, "\r") || strings.HasPrefix(str, "\u2028") || strings.HasPrefix(str, "\u2029")
}

func isWhitespace(str string) bool {
	// allow empty string too since we went to allow
	// `      ${''}
	// `;
	//
	// in addition to
	// `${'        '}
	// `;

	for _, r := range str {
		if !utils.IsStrWhiteSpace(r) {
			return false
		}
	}
	return true
}

func endsWithUnescapedDollarSign(str string) bool {
	if !strings.HasSuffix(str, "$") {
		return false
	}

	backslashes := 0
	for i := len(str) - 2; i >= 0 && str[i] == '\\'; i-- {
		backslashes++
	}
	return backslashes%2 == 0
}

func endsWithNullCharacterEscape(str string) bool {
	if !strings.HasSuffix(str, "0") {
		return false
	}

	backslashes := 0
	for i := len(str) - 2; i >= 0 && str[i] == '\\'; i-- {
		backslashes++
	}
	return backslashes%2 == 1
}

func isDecimalDigit(character byte) bool {
	return character >= '0' && character <= '9'
}

func escapeTemplateRawText(text string) string {
	var builder strings.Builder
	for i := range len(text) {
		needsEscape := text[i] == '`' || (text[i] == '$' && i+1 < len(text) && text[i+1] == '{')
		if needsEscape {
			backslashes := 0
			for j := i - 1; j >= 0 && text[j] == '\\'; j-- {
				backslashes++
			}
			if backslashes%2 == 0 {
				builder.WriteByte('\\')
			}
		}
		builder.WriteByte(text[i])
	}
	return builder.String()
}

func canonicalNumericLiteralText(text string) string {
	text = strings.ReplaceAll(text, "_", "")
	return jsnum.FromString(text).String()
}

func canonicalBigIntLiteralText(text string) string {
	return jsnum.ParsePseudoBigInt(strings.ReplaceAll(text, "_", ""))
}

var NoUnnecessaryTemplateExpressionRule = rule.Rule{
	Name: "no-unnecessary-template-expression",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		sourceText := ctx.SourceFile.Text()

		nodeText := func(node *ast.Node) string {
			textRange := utils.TrimNodeTextRange(ctx.SourceFile, node)
			return sourceText[textRange.Pos():textRange.End()]
		}

		reportSingleInterpolation := func(template *ast.Node, interpolation *ast.Node, spanLiteral *ast.Node, fix bool) {
			start := utils.TrimNodeTextRange(ctx.SourceFile, interpolation).Pos()
			for range 2 {
				_, size := utf8.DecodeLastRuneInString(sourceText[:start])
				start -= size
			}
			diagnostic := rule.RuleDiagnostic{
				Range:   core.NewTextRange(start, spanLiteral.Pos()+1),
				Message: buildNoUnnecessaryTemplateExpressionMessage(),
			}
			buildFixes := func() []rule.RuleFix {
				text := nodeText(interpolation)
				parentIsNullishCoalescing := ast.IsBinaryExpression(template.Parent) &&
					template.Parent.AsBinaryExpression().OperatorToken.Kind == ast.KindQuestionQuestionToken
				interpolationIsLogical := ast.IsBinaryExpression(interpolation) &&
					(interpolation.AsBinaryExpression().OperatorToken.Kind == ast.KindBarBarToken ||
						interpolation.AsBinaryExpression().OperatorToken.Kind == ast.KindAmpersandAmpersandToken)
				needsParentheses := parentIsNullishCoalescing && interpolationIsLogical ||
					ast.IsExpression(template.Parent) &&
						ast.GetExpressionPrecedence(interpolation) <= ast.GetExpressionPrecedence(template.Parent)
				if needsParentheses {
					text = "(" + text + ")"
				}

				return []rule.RuleFix{rule.RuleFixReplace(ctx.SourceFile, template, text)}
			}

			if fix {
				ctx.ReportDiagnosticWithFixes(diagnostic, buildFixes)
				return
			}

			ctx.ReportDiagnosticWithSuggestions(diagnostic, func() []rule.RuleSuggestion {
				return []rule.RuleSuggestion{{
					Message:  buildSuggestRemoveMessage(),
					FixesArr: buildFixes(),
				}}
			})
		}

		hasCommentsBetweenTokens := func(pos int, end int) bool {
			if pos >= end {
				return false
			}
			s := scanner.GetScannerForSourceFile(ctx.SourceFile, pos)
			for {
				if utils.HasCommentsInRange(ctx.SourceFile, core.NewTextRange(pos, end)) {
					return true
				}
				if s.TokenStart() >= end || s.Token() == ast.KindEndOfFile {
					return false
				}
				pos = s.TokenEnd()
				s.Scan()
			}
		}

		var hasCommentsInNode func(node *ast.Node) bool
		hasCommentsInNode = func(node *ast.Node) bool {
			pos := node.Pos()
			hasChildren := false
			if node.ForEachChild(func(child *ast.Node) bool {
				hasChildren = true
				if hasCommentsBetweenTokens(pos, child.Pos()) || hasCommentsInNode(child) {
					return true
				}
				pos = child.End()
				return false
			}) {
				return true
			}
			if !hasChildren && ast.IsTokenKind(node.Kind) {
				return node.Kind != ast.KindJsxText && utils.HasCommentsInRange(ctx.SourceFile, node.Loc)
			}
			return hasCommentsBetweenTokens(pos, node.End())
		}

		hasCommentsInInterpolation := func(interpolation *ast.Node, nextQuasiLiteral *ast.TemplateMiddleOrTail) bool {
			nextQuasiStart := utils.TrimNodeTextRange(ctx.SourceFile, nextQuasiLiteral).Pos()
			text := sourceText[interpolation.Pos():nextQuasiStart]
			if !strings.Contains(text, "//") && !strings.Contains(text, "/*") {
				return false
			}
			return hasCommentsInNode(interpolation) || utils.HasCommentsInRange(ctx.SourceFile, core.NewTextRange(nextQuasiLiteral.Pos(), nextQuasiStart))
		}

		isUnnecessaryValueInterpolation := func(interpolation *ast.Node, nextQuasiLiteral *ast.TemplateMiddleOrTail) bool {
			if hasCommentsInInterpolation(interpolation, nextQuasiLiteral) {
				return false
			}

			expression := ast.SkipTypeParentheses(ast.SkipParentheses(interpolation))
			if ast.IsLiteralTypeNode(expression) {
				expression = expression.AsLiteralTypeNode().Literal
			}

			if isFixableIdentifier(expression) {
				return true
			}

			if ast.IsStringLiteralLike(expression) {
				var raw string
				if nextQuasiLiteral.Kind == ast.KindTemplateMiddle {
					raw = nextQuasiLiteral.AsTemplateMiddle().RawText
				} else {
					raw = nextQuasiLiteral.AsTemplateTail().RawText
				}

				value := expression.Text()
				if expression.Kind == ast.KindNoSubstitutionTemplateLiteral {
					textRange := utils.TrimNodeTextRange(ctx.SourceFile, expression)
					value = sourceText[textRange.Pos()+1 : textRange.End()-1]
				}

				// allow trailing whitespace literal
				return !startsWithNewline(raw) || !isWhitespace(value)
			}

			return isAnyLiteral(expression) || ast.IsTemplateExpression(expression)
		}

		getRawText := func(literal *ast.TemplateMiddleOrTail) string {
			if literal.Kind == ast.KindTemplateMiddle {
				return literal.AsTemplateMiddle().RawText
			}
			return literal.AsTemplateTail().RawText
		}

		getLiteral := func(node *ast.Node) *ast.Node {
			if ast.IsLiteralTypeNode(node) {
				node = node.AsLiteralTypeNode().Literal
			}
			if ast.IsLiteralExpression(node) {
				return node
			}
			return nil
		}

		getTemplateLiteral := func(node *ast.Node) *ast.Node {
			if ast.IsLiteralTypeNode(node) {
				node = node.AsLiteralTypeNode().Literal
			}
			if ast.IsTemplateExpression(node) {
				return node
			}
			return nil
		}

		buildLiteralReplacementText := func(literal *ast.Node, nextCharacter byte) string {
			textRange := utils.TrimNodeTextRange(ctx.SourceFile, literal)
			var text string
			switch literal.Kind {
			case ast.KindStringLiteral:
				rawText := sourceText[textRange.Pos()+1 : textRange.End()-1]
				text = rawText
			case ast.KindNoSubstitutionTemplateLiteral:
				rawText := sourceText[textRange.Pos()+1 : textRange.End()-1]
				text = rawText
			case ast.KindNumericLiteral:
				text = canonicalNumericLiteralText(literal.Text())
			case ast.KindBigIntLiteral:
				text = canonicalBigIntLiteralText(literal.Text())
			case ast.KindRegularExpressionLiteral:
				text = strings.ReplaceAll(literal.Text(), `\`, `\\`)
			default:
				text = nodeText(literal)
			}

			text = escapeTemplateRawText(text)
			if nextCharacter == '{' && endsWithUnescapedDollarSign(text) {
				text = text[:len(text)-1] + `\$`
			}
			if isDecimalDigit(nextCharacter) && endsWithNullCharacterEscape(text) {
				text = text[:len(text)-1] + "x00"
			}
			return text
		}

		isTrivialInterpolation := func(templateSpans *ast.NodeList, head *ast.TemplateHeadNode, interpolation *ast.Node, firstSpanLiteral *ast.Node) bool {
			return len(templateSpans.Nodes) == 1 && head.AsTemplateHead().RawText == "" && getRawText(firstSpanLiteral) == "" && !hasCommentsInInterpolation(interpolation, firstSpanLiteral)
		}

		isEnumMemberType := func(t *checker.Type) bool {
			return utils.TypeRecurser(t, func(t *checker.Type) bool {
				symbol := checker.Type_symbol(t)
				return symbol != nil && symbol.ValueDeclaration() != nil && ast.IsEnumMember(symbol.ValueDeclaration())
			})
		}

		checkTemplateSpans := func(templateSpans *ast.NodeList, head *ast.TemplateHeadNode) {
			// The first character of the text that follows the current interpolation once every
			// interpolation to its right is fixed, or 0 when nothing follows it.
			var nextCharacter byte

			for i := len(templateSpans.Nodes) - 1; i >= 0; i-- {
				span := templateSpans.Nodes[i]
				var prevQuasiEnd int
				if i == 0 {
					prevQuasiEnd = head.End()
				} else {
					prevQuasiEnd = templateSpans.Nodes[i-1].End()
				}

				var expr *ast.Node
				var literal *ast.TemplateMiddleOrTail
				if span.Kind == ast.KindTemplateSpan {
					s := span.AsTemplateSpan()
					expr = s.Expression
					literal = s.Literal
				} else {
					s := span.AsTemplateLiteralTypeSpan()
					expr = s.Type
					literal = s.Literal
				}

				if !isUnnecessaryValueInterpolation(expr, literal) {
					nextCharacter = '$'
					continue
				}
				expr = ast.SkipTypeParentheses(ast.SkipParentheses(expr))

				raw := getRawText(literal)
				if raw != "" {
					nextCharacter = raw[0]
				}

				exprRange := utils.TrimNodeTextRange(ctx.SourceFile, expr)
				fixes := []rule.RuleFix{
					rule.RuleFixRemoveRange(core.NewTextRange(prevQuasiEnd-2, exprRange.Pos())),
					rule.RuleFixRemoveRange(core.NewTextRange(exprRange.End(), utils.TrimNodeTextRange(ctx.SourceFile, literal).Pos()+1)),
				}

				if literal := getLiteral(expr); literal != nil {
					replacement := buildLiteralReplacementText(literal, nextCharacter)
					if replacement != "" {
						nextCharacter = replacement[0]
					}
					fixes = append(fixes, rule.RuleFixReplace(ctx.SourceFile, literal, replacement))
				} else if templateLiteral := getTemplateLiteral(expr); templateLiteral != nil {
					templateLiteralRange := utils.TrimNodeTextRange(ctx.SourceFile, templateLiteral)
					templateExpr := templateLiteral.AsTemplateExpression()
					lastSpan := templateExpr.TemplateSpans.Nodes[len(templateExpr.TemplateSpans.Nodes)-1].AsTemplateSpan()
					lastRaw := lastSpan.Literal.RawText()
					if nextCharacter == '{' && endsWithUnescapedDollarSign(lastRaw) {
						fixes = append(fixes, rule.RuleFixReplaceRange(core.NewTextRange(templateLiteralRange.End()-2, templateLiteralRange.End()-2), `\`))
					}
					if isDecimalDigit(nextCharacter) && endsWithNullCharacterEscape(lastRaw) {
						fixes = append(fixes, rule.RuleFixReplaceRange(core.NewTextRange(templateLiteralRange.End()-2, templateLiteralRange.End()-1), "x00"))
					}
					if headRaw := templateExpr.Head.AsTemplateHead().RawText; headRaw != "" {
						nextCharacter = headRaw[0]
					}
					fixes = append(fixes,
						rule.RuleFixRemoveRange(core.NewTextRange(templateLiteralRange.Pos(), templateLiteralRange.Pos()+1)),
						rule.RuleFixRemoveRange(core.NewTextRange(templateLiteralRange.End()-1, templateLiteralRange.End())),
					)
				} else {
					nextCharacter = nodeText(expr)[0]
				}

				prevRaw := ""
				if i == 0 {
					prevRaw = head.AsTemplateHead().RawText
				} else {
					prevSpan := templateSpans.Nodes[i-1]
					if prevSpan.Kind == ast.KindTemplateSpan {
						prevRaw = prevSpan.AsTemplateSpan().Literal.RawText()
					} else {
						prevRaw = prevSpan.AsTemplateLiteralTypeSpan().Literal.RawText()
					}
				}
				if nextCharacter == '{' && endsWithUnescapedDollarSign(prevRaw) {
					fixes = append(fixes, rule.RuleFixReplaceRange(core.NewTextRange(prevQuasiEnd-3, prevQuasiEnd-2), `\$`))
				}
				if isDecimalDigit(nextCharacter) && endsWithNullCharacterEscape(prevRaw) {
					fixes = append(fixes, rule.RuleFixReplaceRange(core.NewTextRange(prevQuasiEnd-3, prevQuasiEnd-2), "x00"))
				}

				reportRange := core.NewTextRange(prevQuasiEnd-2, utils.TrimNodeTextRange(ctx.SourceFile, literal).Pos()+1)
				ctx.ReportDiagnosticWithFixes(rule.RuleDiagnostic{
					Range:   reportRange,
					Message: buildNoUnnecessaryTemplateExpressionMessage(),
				}, func() []rule.RuleFix {
					return fixes
				})
			}
		}

		return rule.RuleListeners{
			ast.KindTemplateExpression: func(node *ast.Node) {
				if ast.IsTaggedTemplateExpression(node.Parent) {
					return
				}

				expr := node.AsTemplateExpression()
				firstSpan := expr.TemplateSpans.Nodes[0].AsTemplateSpan()

				if isTrivialInterpolation(expr.TemplateSpans, expr.Head, firstSpan.Expression, firstSpan.Literal) {
					expressionType := ctx.TypeChecker.GetTypeAtLocation(firstSpan.Expression)
					constraintType, _ := utils.GetConstraintInfo(ctx.TypeChecker, expressionType)

					if constraintType != nil && isUnderlyingTypeString(constraintType) {
						reportSingleInterpolation(node, firstSpan.Expression, firstSpan.Literal, utils.IsTypeFlagSet(expressionType, checker.TypeFlagsString))
						return
					}
				}

				checkTemplateSpans(expr.TemplateSpans, expr.Head)
			},
			ast.KindTemplateLiteralType: func(node *ast.Node) {
				expr := node.AsTemplateLiteralTypeNode()
				firstSpan := expr.TemplateSpans.Nodes[0].AsTemplateLiteralTypeSpan()

				if isTrivialInterpolation(expr.TemplateSpans, expr.Head, firstSpan.Type, firstSpan.Literal) {
					constraintType, isTypeParameter := utils.GetConstraintInfo(ctx.TypeChecker, ctx.TypeChecker.GetTypeAtLocation(firstSpan.Type))

					if constraintType != nil && !isTypeParameter && isUnderlyingTypeString(constraintType) && !isEnumMemberType(constraintType) {
						reportSingleInterpolation(node, firstSpan.Type, firstSpan.Literal, true)
						return
					}
				}

				checkTemplateSpans(expr.TemplateSpans, expr.Head)
			},
		}
	},
}
