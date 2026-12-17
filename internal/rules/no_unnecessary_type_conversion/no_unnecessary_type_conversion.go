package no_unnecessary_type_conversion

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/microsoft/TypeScript/tsc/shim/ast"
	"github.com/microsoft/TypeScript/tsc/shim/checker"
	"github.com/microsoft/TypeScript/tsc/shim/core"
	"github.com/microsoft/TypeScript/tsc/shim/scanner"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

// Built-in symbol-name sets for each conversion function, hoisted to package
// scope so they aren't reallocated on every matching call expression.
var (
	bigIntConversionBuiltins  = []string{"BigInt", "BigIntConstructor"}
	booleanConversionBuiltins = []string{"Boolean", "BooleanConstructor"}
	numberConversionBuiltins  = []string{"Number", "NumberConstructor"}
	stringConversionBuiltins  = []string{"String", "StringConstructor"}
)

func buildUnnecessaryTypeConversionDiagnostic(conversion, expression core.TextRange, expressionType string) rule.RuleDiagnostic {
	return rule.RuleDiagnostic{
		Message: rule.RuleMessage{
			Id:          "unnecessaryTypeConversion",
			Description: "This type conversion does not change the type or value of the expression.",
		},
		Range: conversion,
		LabeledRanges: []rule.RuleLabeledRange{
			{
				Range: expression,
				Label: fmt.Sprintf("This expression already has type '%s'.", expressionType),
			},
		},
	}
}

func buildSuggestRemoveMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "suggestRemove",
		Description: "Remove the type conversion.",
	}
}

func buildSuggestSatisfiesMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "suggestSatisfies",
		Description: "Instead, assert that the value satisfies the primitive type.",
	}
}

func findEnclosingExpressionStatementAtStart(sourceFile *ast.SourceFile, node *ast.Node) *ast.Node {
	start := utils.TrimNodeTextRange(sourceFile, node).Pos()
	for ancestor := node.Parent; ancestor != nil; ancestor = ancestor.Parent {
		if utils.TrimNodeTextRange(sourceFile, ancestor).Pos() != start {
			return nil
		}
		if ast.IsExpressionStatement(ancestor) {
			return ancestor
		}
	}
	return nil
}

func statementEndsWithoutASIHazard(sourceText string, stmt *ast.Node) bool {
	for stmt != nil {
		if end := stmt.End(); end > 0 && end <= len(sourceText) && sourceText[end-1] == ';' {
			return true
		}
		switch stmt.Kind {
		case ast.KindBlock,
			ast.KindSwitchStatement,
			ast.KindTryStatement,
			ast.KindDoStatement,
			ast.KindClassDeclaration,
			ast.KindInterfaceDeclaration,
			ast.KindEnumDeclaration,
			ast.KindModuleBlock:
			return true
		case ast.KindFunctionDeclaration:
			return stmt.Body() != nil
		case ast.KindModuleDeclaration:
			stmt = stmt.AsModuleDeclaration().Body
		case ast.KindIfStatement:
			ifStmt := stmt.AsIfStatement()
			if ifStmt.ElseStatement != nil {
				stmt = ifStmt.ElseStatement
			} else {
				stmt = ifStmt.ThenStatement
			}
		case ast.KindWhileStatement,
			ast.KindForStatement,
			ast.KindForInStatement,
			ast.KindForOfStatement,
			ast.KindWithStatement,
			ast.KindLabeledStatement:
			stmt = stmt.Statement()
		default:
			return false
		}
	}
	return false
}

func statementStartsWithASIContinuation(sourceFile *ast.SourceFile, stmt *ast.Node) bool {
	switch scanner.ScanTokenAtPosition(sourceFile, stmt.Pos()) {
	case ast.KindOpenParenToken,
		ast.KindOpenBracketToken,
		ast.KindNoSubstitutionTemplateLiteral,
		ast.KindTemplateHead,
		ast.KindSlashToken,
		ast.KindSlashEqualsToken,
		ast.KindPlusToken,
		ast.KindMinusToken,
		ast.KindLessThanToken:
		return true
	default:
		return false
	}
}

func needsLeadingSemicolon(sourceFile *ast.SourceFile, node *ast.Node, replacement string) bool {
	if len(replacement) == 0 {
		return false
	}
	switch replacement[0] {
	case '(', '[', '`', '/':
	default:
		return false
	}

	exprStmt := findEnclosingExpressionStatementAtStart(sourceFile, node)
	if exprStmt == nil || exprStmt.Parent == nil || !exprStmt.Parent.CanHaveStatements() {
		return false
	}

	stmts := exprStmt.Parent.Statements()
	idx := slices.Index(stmts, exprStmt)
	if idx <= 0 {
		return false
	}

	return !statementEndsWithoutASIHazard(sourceFile.Text(), stmts[idx-1])
}

func removingStatementCausesASIHazard(sourceFile *ast.SourceFile, stmt *ast.Node) bool {
	stmts := stmt.Parent.Statements()
	idx := slices.Index(stmts, stmt)
	if idx <= 0 || idx+1 >= len(stmts) {
		return false
	}
	return !statementEndsWithoutASIHazard(sourceFile.Text(), stmts[idx-1]) &&
		statementStartsWithASIContinuation(sourceFile, stmts[idx+1])
}

func needsStartOfStatementOrArrowParens(sourceFile *ast.SourceFile, node *ast.Node, innerNode *ast.Node) bool {
	s := scanner.GetScannerForSourceFile(sourceFile, innerNode.Pos())
	firstToken := s.Token()
	statementStartToken := firstToken
	switch firstToken {
	case ast.KindAsyncKeyword:
		if s.Scan() == ast.KindFunctionKeyword && !s.HasPrecedingLineBreak() {
			statementStartToken = ast.KindFunctionKeyword
		}
	case ast.KindAtToken:
		statementStartToken = ast.KindClassKeyword
	}
	return utils.IsStartOfExpressionStatementNeedingParentheses(sourceFile, node, statementStartToken) ||
		utils.IsStartOfArrowFunctionBodyNeedingParentheses(sourceFile, node, firstToken)
}

func needsNumericLiteralMemberParens(node *ast.Node, innerNode *ast.Node, code string) bool {
	if !ast.IsNumericLiteral(innerNode) || strings.ContainsAny(code, ".eExXbBoO") {
		return false
	}
	return ast.IsPropertyAccessExpression(node.Parent) &&
		node.Parent.AsPropertyAccessExpression().Expression == node &&
		node.Parent.AsPropertyAccessExpression().QuestionDotToken == nil
}

func needsLeadingSpace(sourceText string, pos int, replacement string) bool {
	if pos <= 0 || len(replacement) == 0 {
		return false
	}
	prevRune, _ := utf8.DecodeLastRuneInString(sourceText[:pos])
	nextRune, _ := utf8.DecodeRuneInString(replacement)
	if scanner.IsIdentifierPart(prevRune) && scanner.IsIdentifierPart(nextRune) {
		return true
	}
	return prevRune == '/' && nextRune == '/' && (pos < 2 || sourceText[pos-2] != '*')
}

func needsTrailingSpace(sourceText string, end int, replacement string) bool {
	if end >= len(sourceText) || len(replacement) == 0 {
		return false
	}
	lastRune, _ := utf8.DecodeLastRuneInString(replacement)
	nextRune, _ := utf8.DecodeRuneInString(sourceText[end:])
	return scanner.IsIdentifierPart(lastRune) && scanner.IsIdentifierPart(nextRune)
}

var NoUnnecessaryTypeConversionRule = rule.Rule{
	Name: "no-unnecessary-type-conversion",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		sourceText := ctx.SourceFile.Text()

		doesUnderlyingTypeMatchFlag := func(t *checker.Type, typeFlag checker.TypeFlags) bool {
			return utils.Every(utils.UnionTypeParts(t), func(part *checker.Type) bool {
				return utils.IsTypeFlagSet(part, typeFlag)
			})
		}

		isEmptyStringLiteral := func(node *ast.Node) bool {
			node = ast.SkipParentheses(node)
			return ast.IsStringLiteral(node) && node.AsStringLiteral().Text == ""
		}

		isEnumType := func(t *checker.Type) bool {
			return utils.IsTypeFlagSet(t, checker.TypeFlagsEnumLike)
		}

		isEnumMemberType := func(t *checker.Type) bool {
			symbol := checker.Type_symbol(t)
			return symbol != nil && symbol.Flags()&ast.SymbolFlagsEnumMember != 0
		}

		isAllNumberLiteralIntegers := func(t *checker.Type) bool {
			parts := utils.UnionTypeParts(t)
			if len(parts) == 0 {
				return false
			}

			for _, part := range parts {
				if !utils.IsTypeFlagSet(part, checker.TypeFlagsNumberLiteral) {
					return false
				}

				literal := part.AsLiteralType()
				if literal == nil {
					return false
				}

				value, err := strconv.ParseFloat(literal.String(), 64)
				if err != nil || math.Trunc(value) != value || value < math.MinInt32 || value > math.MaxInt32 {
					return false
				}
			}

			return true
		}

		isNodeParenthesized := func(node *ast.Node) bool {
			return ast.IsParenthesizedExpression(node.Parent) &&
				node.Parent.AsParenthesizedExpression().Expression == node
		}

		isWeakPrecedenceParent := func(node *ast.Node) bool {
			parent := node.Parent
			if parent == nil {
				return false
			}

			switch parent.Kind {
			case ast.KindPostfixUnaryExpression,
				ast.KindPrefixUnaryExpression,
				ast.KindBinaryExpression,
				ast.KindConditionalExpression,
				ast.KindAwaitExpression,
				ast.KindNonNullExpression,
				ast.KindTypeAssertionExpression,
				ast.KindTypeOfExpression,
				ast.KindVoidExpression,
				ast.KindDeleteExpression:
				return true
			}

			if ast.IsPropertyAccessExpression(parent) {
				return parent.AsPropertyAccessExpression().Expression == node
			}
			if ast.IsElementAccessExpression(parent) {
				return parent.AsElementAccessExpression().Expression == node
			}
			if ast.IsCallExpression(parent) || ast.IsNewExpression(parent) {
				return parent.Expression() == node
			}
			if ast.IsTaggedTemplateExpression(parent) {
				return parent.AsTaggedTemplateExpression().Tag == node
			}

			return false
		}

		getNodeText := func(node *ast.Node) string {
			r := utils.TrimNodeTextRange(ctx.SourceFile, node)
			return sourceText[r.Pos():r.End()]
		}

		buildWrappingFix := func(node *ast.Node, innerNodes []*ast.Node, wrap func(code ...string) string) rule.RuleFix {
			innerCodes := make([]string, len(innerNodes))
			for i, innerNode := range innerNodes {
				code := getNodeText(innerNode)
				if !utils.IsStrongPrecedenceNode(innerNode) ||
					(ast.IsNewExpression(innerNode) && innerNode.ArgumentList() == nil) {
					code = "(" + code + ")"
				}
				innerCodes[i] = code
			}

			var code string
			if wrap == nil {
				code = strings.Join(innerCodes, "")
				if len(innerNodes) == 1 && needsNumericLiteralMemberParens(node, innerNodes[0], code) {
					code = "(" + code + ")"
				}
			} else {
				code = wrap(innerCodes...)
				if isWeakPrecedenceParent(node) && !isNodeParenthesized(node) {
					code = "(" + code + ")"
				}
			}

			if len(innerNodes) == 1 && !strings.HasPrefix(code, "(") && needsStartOfStatementOrArrowParens(ctx.SourceFile, node, innerNodes[0]) {
				code = "(" + code + ")"
			}

			if needsLeadingSemicolon(ctx.SourceFile, node, code) {
				code = ";" + code
			}

			nodeRange := utils.TrimNodeTextRange(ctx.SourceFile, node)
			if needsLeadingSpace(sourceText, nodeRange.Pos(), code) {
				code = " " + code
			}
			if needsTrailingSpace(sourceText, nodeRange.End(), code) {
				code = code + " "
			}

			return rule.RuleFixReplaceRange(nodeRange, code)
		}

		buildSuggestions := func(node *ast.Node, primitiveType string, innerNodes ...*ast.Node) []rule.RuleSuggestion {
			return []rule.RuleSuggestion{
				{
					Message: buildSuggestRemoveMessage(),
					FixesArr: []rule.RuleFix{
						buildWrappingFix(node, innerNodes, nil),
					},
				},
				{
					Message: buildSuggestSatisfiesMessage(),
					FixesArr: []rule.RuleFix{
						buildWrappingFix(node, innerNodes, func(code ...string) string {
							return code[0] + " satisfies " + primitiveType
						}),
					},
				},
			}
		}

		reportBinaryPlus := func(node *ast.Node) {
			expr := node.AsBinaryExpression()
			left := ast.SkipParentheses(expr.Left)
			right := ast.SkipParentheses(expr.Right)

			if isEmptyStringLiteral(right) {
				leftType := ctx.TypeChecker.GetTypeAtLocation(left)
				if doesUnderlyingTypeMatchFlag(leftType, checker.TypeFlagsStringLike) {
					ctx.ReportDiagnosticWithSuggestions(
						buildUnnecessaryTypeConversionDiagnostic(
							core.NewTextRange(left.End(), node.End()),
							utils.TrimNodeTextRange(ctx.SourceFile, left),
							ctx.TypeChecker.TypeToString(leftType),
						),
						func() []rule.RuleSuggestion {
							return buildSuggestions(node, "string", left)
						})
				}
				return
			}

			if isEmptyStringLiteral(left) {
				rightType := ctx.TypeChecker.GetTypeAtLocation(right)
				if doesUnderlyingTypeMatchFlag(rightType, checker.TypeFlagsStringLike) {
					rightStart := utils.TrimNodeTextRange(ctx.SourceFile, right).Pos()
					ctx.ReportDiagnosticWithSuggestions(
						buildUnnecessaryTypeConversionDiagnostic(
							core.NewTextRange(utils.TrimNodeTextRange(ctx.SourceFile, node).Pos(), rightStart),
							utils.TrimNodeTextRange(ctx.SourceFile, right),
							ctx.TypeChecker.TypeToString(rightType),
						),
						func() []rule.RuleSuggestion {
							return buildSuggestions(node, "string", right)
						},
					)
				}
			}
		}

		reportPlusEquals := func(node *ast.Node) {
			expr := node.AsBinaryExpression()
			if !isEmptyStringLiteral(expr.Right) {
				return
			}
			if !ast.IsIdentifier(expr.Left) {
				return
			}

			leftType := ctx.TypeChecker.GetTypeAtLocation(expr.Left)
			if !doesUnderlyingTypeMatchFlag(leftType, checker.TypeFlagsStringLike) {
				return
			}

			ctx.ReportDiagnosticWithSuggestions(
				buildUnnecessaryTypeConversionDiagnostic(
					utils.TrimNodeTextRange(ctx.SourceFile, node),
					utils.TrimNodeTextRange(ctx.SourceFile, expr.Left),
					ctx.TypeChecker.TypeToString(leftType),
				),
				func() []rule.RuleSuggestion {
					removeFix := buildWrappingFix(node, []*ast.Node{expr.Left}, nil)
					if ast.IsExpressionStatement(node.Parent) {
						if node.Parent.Parent != nil && node.Parent.Parent.CanHaveStatements() {
							if removingStatementCausesASIHazard(ctx.SourceFile, node.Parent) {
								removeFix = rule.RuleFixReplace(ctx.SourceFile, node.Parent, ";")
							} else {
								removeFix = rule.RuleFixRemove(ctx.SourceFile, node.Parent)
							}
						} else {
							removeFix = rule.RuleFixReplace(ctx.SourceFile, node.Parent, "{}")
						}
					}

					return []rule.RuleSuggestion{
						{
							Message:  buildSuggestRemoveMessage(),
							FixesArr: []rule.RuleFix{removeFix},
						},
						{
							Message: buildSuggestSatisfiesMessage(),
							FixesArr: []rule.RuleFix{
								buildWrappingFix(node, []*ast.Node{expr.Left}, func(code ...string) string {
									return code[0] + " satisfies string"
								}),
							},
						},
					}
				},
			)
		}

		reportBuiltInConversionCall := func(node *ast.CallExpression) {
			callee := ast.SkipParentheses(node.Expression)
			if !ast.IsIdentifier(callee) || len(node.Arguments.Nodes) != 1 {
				return
			}

			arg := node.Arguments.Nodes[0]
			if ast.IsSpreadElement(arg) {
				return
			}

			var (
				typeFlag checker.TypeFlags
				ok       bool
				builtins []string
			)
			switch callee.AsIdentifier().Text {
			case "BigInt":
				typeFlag = checker.TypeFlagsBigIntLike
				builtins = bigIntConversionBuiltins
				ok = true
			case "Boolean":
				typeFlag = checker.TypeFlagsBooleanLike
				builtins = booleanConversionBuiltins
				ok = true
			case "Number":
				typeFlag = checker.TypeFlagsNumberLike
				builtins = numberConversionBuiltins
				ok = true
			case "String":
				typeFlag = checker.TypeFlagsStringLike
				builtins = stringConversionBuiltins
				ok = true
			}

			if !ok {
				return
			}

			if symbol := ctx.TypeChecker.GetSymbolAtLocation(callee); symbol != nil && utils.Some(symbol.Declarations(), func(declaration *ast.Node) bool {
				return ast.GetSourceFileOfNode(declaration) == ctx.SourceFile
			}) {
				return
			}

			calleeType := ctx.TypeChecker.GetTypeAtLocation(callee)
			if !utils.IsBuiltinSymbolLike(ctx.Program, ctx.TypeChecker, calleeType, builtins...) {
				return
			}

			argType := utils.GetConstrainedTypeAtLocation(ctx.TypeChecker, arg)
			if !doesUnderlyingTypeMatchFlag(argType, typeFlag) {
				return
			}

			primitiveType := strings.ToLower(callee.AsIdentifier().Text)
			ctx.ReportDiagnosticWithSuggestions(
				buildUnnecessaryTypeConversionDiagnostic(
					utils.TrimNodeTextRange(ctx.SourceFile, callee),
					utils.TrimNodeTextRange(ctx.SourceFile, arg),
					ctx.TypeChecker.TypeToString(argType),
				),
				func() []rule.RuleSuggestion {
					return buildSuggestions(node.AsNode(), primitiveType, arg)
				},
			)
		}

		reportStringToStringCall := func(node *ast.CallExpression) {
			if !ast.IsPropertyAccessExpression(node.Expression) || len(node.Arguments.Nodes) != 0 {
				return
			}

			memberExpr := node.Expression.AsPropertyAccessExpression()
			if memberExpr.Name().Text() != "toString" {
				return
			}

			objectType := utils.GetConstrainedTypeAtLocation(ctx.TypeChecker, memberExpr.Expression)
			if isEnumType(objectType) || isEnumMemberType(objectType) {
				return
			}

			if !doesUnderlyingTypeMatchFlag(objectType, checker.TypeFlagsStringLike) {
				return
			}

			ctx.ReportDiagnosticWithSuggestions(
				buildUnnecessaryTypeConversionDiagnostic(
					utils.TrimNodeTextRange(ctx.SourceFile, memberExpr.Name()).WithEnd(node.AsNode().End()),
					utils.TrimNodeTextRange(ctx.SourceFile, memberExpr.Expression),
					ctx.TypeChecker.TypeToString(objectType),
				),
				func() []rule.RuleSuggestion {
					return buildSuggestions(node.AsNode(), "string", memberExpr.Expression)
				},
			)
		}

		reportUnaryPlus := func(node *ast.Node) {
			expr := node.AsPrefixUnaryExpression()
			if expr.Operator != ast.KindPlusToken {
				return
			}

			argType := ctx.TypeChecker.GetTypeAtLocation(expr.Operand)
			if !doesUnderlyingTypeMatchFlag(argType, checker.TypeFlagsNumberLike) {
				return
			}

			ctx.ReportDiagnosticWithSuggestions(
				buildUnnecessaryTypeConversionDiagnostic(
					core.NewTextRange(
						utils.TrimNodeTextRange(ctx.SourceFile, node).Pos(),
						utils.TrimNodeTextRange(ctx.SourceFile, expr.Operand).Pos(),
					),
					utils.TrimNodeTextRange(ctx.SourceFile, expr.Operand),
					ctx.TypeChecker.TypeToString(argType),
				),
				func() []rule.RuleSuggestion {
					return buildSuggestions(node, "number", expr.Operand)
				},
			)
		}

		reportDoubleBang := func(node *ast.Node) {
			expr := node.AsPrefixUnaryExpression()
			outerNode := ast.WalkUpParenthesizedExpressions(node.Parent)
			if expr.Operator != ast.KindExclamationToken ||
				!ast.IsPrefixUnaryExpression(outerNode) ||
				outerNode.AsPrefixUnaryExpression().Operator != ast.KindExclamationToken ||
				ast.SkipParentheses(outerNode.AsPrefixUnaryExpression().Operand) != node {
				return
			}

			argType := ctx.TypeChecker.GetTypeAtLocation(expr.Operand)
			if !doesUnderlyingTypeMatchFlag(argType, checker.TypeFlagsBooleanLike) {
				return
			}

			outerStart := utils.TrimNodeTextRange(ctx.SourceFile, outerNode).Pos()
			innerStart := utils.TrimNodeTextRange(ctx.SourceFile, node).Pos()
			ctx.ReportDiagnosticWithSuggestions(
				buildUnnecessaryTypeConversionDiagnostic(
					core.NewTextRange(outerStart, innerStart+1),
					utils.TrimNodeTextRange(ctx.SourceFile, expr.Operand),
					ctx.TypeChecker.TypeToString(argType),
				),
				func() []rule.RuleSuggestion {
					return buildSuggestions(outerNode, "boolean", expr.Operand)
				},
			)
		}

		reportDoubleTilde := func(node *ast.Node) {
			expr := node.AsPrefixUnaryExpression()
			outerNode := ast.WalkUpParenthesizedExpressions(node.Parent)
			if expr.Operator != ast.KindTildeToken ||
				!ast.IsPrefixUnaryExpression(outerNode) ||
				outerNode.AsPrefixUnaryExpression().Operator != ast.KindTildeToken ||
				ast.SkipParentheses(outerNode.AsPrefixUnaryExpression().Operand) != node {
				return
			}

			argType := ctx.TypeChecker.GetTypeAtLocation(expr.Operand)
			if !isAllNumberLiteralIntegers(argType) {
				return
			}

			outerStart := utils.TrimNodeTextRange(ctx.SourceFile, outerNode).Pos()
			innerStart := utils.TrimNodeTextRange(ctx.SourceFile, node).Pos()
			ctx.ReportDiagnosticWithSuggestions(
				buildUnnecessaryTypeConversionDiagnostic(
					core.NewTextRange(outerStart, innerStart+1),
					utils.TrimNodeTextRange(ctx.SourceFile, expr.Operand),
					ctx.TypeChecker.TypeToString(argType),
				),
				func() []rule.RuleSuggestion {
					return buildSuggestions(outerNode, "number", expr.Operand)
				},
			)
		}

		return rule.RuleListeners{
			ast.KindBinaryExpression: func(node *ast.Node) {
				expr := node.AsBinaryExpression()
				switch expr.OperatorToken.Kind {
				case ast.KindPlusToken:
					reportBinaryPlus(node)
				case ast.KindPlusEqualsToken:
					reportPlusEquals(node)
				}
			},
			ast.KindCallExpression: func(node *ast.Node) {
				callExpr := node.AsCallExpression()
				reportBuiltInConversionCall(callExpr)
				reportStringToStringCall(callExpr)
			},
			ast.KindPrefixUnaryExpression: func(node *ast.Node) {
				reportUnaryPlus(node)
				reportDoubleBang(node)
				reportDoubleTilde(node)
			},
		}
	},
}
