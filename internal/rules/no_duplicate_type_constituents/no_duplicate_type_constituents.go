package no_duplicate_type_constituents

import (
	"fmt"

	"github.com/microsoft/TypeScript/tsc/shim/ast"
	"github.com/microsoft/TypeScript/tsc/shim/checker"
	"github.com/microsoft/TypeScript/tsc/shim/core"
	"github.com/microsoft/TypeScript/tsc/shim/scanner"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

func buildDuplicateMessage(unionOrIntersection unionOrIntersection, previous string) rule.RuleMessage {
	var msg string
	if unionOrIntersection == unionOrIntersection_Intersection {
		msg = "Intersection"
	} else {
		msg = "Union"
	}
	return rule.RuleMessage{
		Id:          "duplicate",
		Description: fmt.Sprintf("%v type constituent is duplicated with %v.", msg, previous),
	}
}
func buildUnnecessaryMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "unnecessary",
		Description: "Explicit undefined is unnecessary on an optional parameter.",
	}
}

func skipParentheses(node *ast.Node) *ast.Node {
	for node != nil {
		switch node.Kind {
		case ast.KindParenthesizedType:
			node = node.AsParenthesizedTypeNode().Type
		case ast.KindParenthesizedExpression:
			node = node.AsParenthesizedExpression().Expression
		default:
			return node
		}
	}
	return node
}

func childNodes(node *ast.Node) []*ast.Node {
	var children []*ast.Node
	node.ForEachChild(func(child *ast.Node) bool {
		children = append(children, child)
		return false
	})
	return children
}

func isSameAstNode(a, b *ast.Node) bool {
	a = skipParentheses(a)
	b = skipParentheses(b)
	if a == nil || b == nil {
		return a == b
	}
	if a.Kind != b.Kind {
		return false
	}

	switch a.Kind {
	case ast.KindIdentifier,
		ast.KindPrivateIdentifier,
		ast.KindStringLiteral,
		ast.KindNumericLiteral,
		ast.KindBigIntLiteral,
		ast.KindNoSubstitutionTemplateLiteral,
		ast.KindTemplateHead,
		ast.KindTemplateMiddle,
		ast.KindTemplateTail,
		ast.KindRegularExpressionLiteral:
		return a.Text() == b.Text()
	case ast.KindTypeOperator:
		if a.AsTypeOperatorNode().Operator != b.AsTypeOperatorNode().Operator {
			return false
		}
	case ast.KindImportType:
		if a.AsImportTypeNode().IsTypeOf != b.AsImportTypeNode().IsTypeOf {
			return false
		}
	case ast.KindPrefixUnaryExpression:
		if a.AsPrefixUnaryExpression().Operator != b.AsPrefixUnaryExpression().Operator {
			return false
		}
	case ast.KindPostfixUnaryExpression:
		if a.AsPostfixUnaryExpression().Operator != b.AsPostfixUnaryExpression().Operator {
			return false
		}
	case ast.KindTypeParameter:
		aParam, bParam := a.AsTypeParameterDeclaration(), b.AsTypeParameterDeclaration()
		if (aParam.Constraint == nil) != (bParam.Constraint == nil) || (aParam.DefaultType == nil) != (bParam.DefaultType == nil) {
			return false
		}
	case ast.KindMappedType:
		aMapped, bMapped := a.AsMappedTypeNode(), b.AsMappedTypeNode()
		if (aMapped.NameType == nil) != (bMapped.NameType == nil) || (aMapped.Type == nil) != (bMapped.Type == nil) {
			return false
		}
	}

	aChildren := childNodes(a)
	bChildren := childNodes(b)
	if len(aChildren) != len(bChildren) {
		return false
	}
	for i := range aChildren {
		if !isSameAstNode(aChildren[i], bChildren[i]) {
			return false
		}
	}
	return true
}

type unionOrIntersection uint8

const (
	unionOrIntersection_Union unionOrIntersection = iota
	unionOrIntersection_Intersection
)

var NoDuplicateTypeConstituentsRule = rule.Rule{
	Name: "no-duplicate-type-constituents",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		opts := utils.UnmarshalOptions[NoDuplicateTypeConstituentsOptions](options, "no-duplicate-type-constituents")

		unwindedParentType := func(node *ast.Node, kind ast.Kind) *ast.Node {
			for {
				node = node.Parent
				if node == nil {
					return nil
				}

				if node.Kind == kind {
					return node
				}

				if node.Kind != ast.KindParenthesizedType {
					return nil
				}
			}
		}

		report := func(
			withFix bool,
			unionOrIntersection unionOrIntersection,
			message rule.RuleMessage,
			constituentNode *ast.Node,
			firstOccurrence *ast.Node,
		) {
			var labeledRanges []rule.RuleLabeledRange
			if firstOccurrence != nil {
				firstRange := utils.TrimNodeTextRange(ctx.SourceFile, firstOccurrence)
				firstText := ctx.SourceFile.Text()[firstRange.Pos():firstRange.End()]
				labeledRanges = []rule.RuleLabeledRange{
					{Label: fmt.Sprintf("Type '%v' is first declared here.", firstText), Range: firstRange},
				}
			}

			innerNode := ast.SkipTypeParentheses(constituentNode)
			innerRange := utils.TrimNodeTextRange(ctx.SourceFile, innerNode)
			reportRange := core.NewTextRange(innerRange.Pos(), utils.TrimNodeTextRange(ctx.SourceFile, constituentNode).End())

			if !withFix {
				ctx.ReportDiagnostic(rule.RuleDiagnostic{
					Range:         reportRange,
					Message:       message,
					LabeledRanges: labeledRanges,
				})
				return
			}

			ctx.ReportDiagnosticWithFixes(rule.RuleDiagnostic{
				Range:         reportRange,
				Message:       message,
				LabeledRanges: labeledRanges,
			}, func() []rule.RuleFix {
				kind := ast.KindUnionType
				if unionOrIntersection == unionOrIntersection_Intersection {
					kind = ast.KindIntersectionType
				}

				parent := unwindedParentType(constituentNode, kind)
				var siblings []*ast.Node
				if kind == ast.KindUnionType {
					siblings = parent.AsUnionTypeNode().Types.Nodes
				} else {
					siblings = parent.AsIntersectionTypeNode().Types.Nodes
				}
				scanStart := parent.Pos()
				for _, sibling := range siblings {
					if sibling.End() > constituentNode.Pos() {
						break
					}
					scanStart = sibling.End()
				}
				s := scanner.GetScannerForSourceFile(ctx.SourceFile, scanStart)
				foundBefore := false
				prevStart := 0
				bracketBeforeTokens := []core.TextRange{}

				for {
					if s.TokenStart() >= constituentNode.Pos() {
						break
					}
					if s.Token() == ast.KindAmpersandToken || s.Token() == ast.KindBarToken {
						foundBefore = true
						prevStart = s.TokenStart()
						bracketBeforeTokens = bracketBeforeTokens[:0]
					} else if s.Token() == ast.KindOpenParenToken {
						bracketBeforeTokens = append(bracketBeforeTokens, s.TokenRange())
					}
					s.Scan()
				}
				fixes := []rule.RuleFix{rule.RuleFixRemoveRange(innerRange)}
				for wrapper := constituentNode; wrapper != innerNode; wrapper = wrapper.AsParenthesizedTypeNode().Type {
					wrapperRange := utils.TrimNodeTextRange(ctx.SourceFile, wrapper)
					fixes = append(fixes,
						rule.RuleFixRemoveRange(core.NewTextRange(wrapperRange.Pos(), wrapperRange.Pos()+1)),
						rule.RuleFixRemoveRange(core.NewTextRange(wrapperRange.End()-1, wrapperRange.End())),
					)
				}
				if foundBefore {
					fixes = append(fixes, rule.RuleFixRemoveRange(core.NewTextRange(prevStart, prevStart+1)))
					for _, before := range bracketBeforeTokens {
						fixes = append(fixes, rule.RuleFixRemoveRange(before))
					}
					s.ResetPos(constituentNode.End())
					for range bracketBeforeTokens {
						s.Scan()
						if s.Token() != ast.KindCloseParenToken {
							panic(fmt.Sprintf("expected next scanned token to be ')', got '%v'", s.Token()))
						}
						fixes = append(fixes, rule.RuleFixRemoveRange(s.TokenRange()))
					}
				} else {
					s.ResetPos(constituentNode.End())

					closingParensCount := 0
					for {
						s.Scan()

						if s.TokenStart() >= parent.End() {
							panic("couldn't find '&' or '|' token")
						}

						if s.Token() == ast.KindAmpersandToken || s.Token() == ast.KindBarToken {
							fixes = append(fixes, rule.RuleFixRemoveRange(s.TokenRange()))
							break
						}
						if s.Token() != ast.KindCloseParenToken {
							panic(fmt.Sprintf("expected next scanned token to be ')', got '%v'", s.Token()))
						}
						closingParensCount++
						fixes = append(fixes, rule.RuleFixRemoveRange(s.TokenRange()))
					}

					openingParens := make([]core.TextRange, 0, closingParensCount)
					s.ResetPos(parent.Pos())
					for range closingParensCount {
						s.Scan()
						if s.Token() == ast.KindOpenParenToken {
							if len(openingParens) < closingParensCount {
								openingParens = append(openingParens, s.TokenRange())
							}
						} else {
							openingParens = openingParens[:0]
						}

						if s.TokenStart() == constituentNode.Pos() {
							if len(openingParens) != closingParensCount {
								panic(fmt.Sprintf("expected to find %v opening parens, found only %v", closingParensCount, len(openingParens)))
							}
							break
						}

						for _, openingParenRange := range openingParens {
							fixes = append(fixes, rule.RuleFixRemoveRange(openingParenRange))
						}
					}
				}

				return fixes
			})
		}

		var checkDuplicateRecursively func(
			withFix bool,
			unionOrIntersection unionOrIntersection,
			constituentNode *ast.Node,
			uniqueConstituents *[]*ast.Node,
			cachedTypeMap map[*checker.Type]*ast.Node,
			forEachNodeType func(t *checker.Type, node *ast.Node),
		) bool
		checkDuplicateRecursively = func(
			withFix bool,
			unionOrIntersection unionOrIntersection,
			constituentNode *ast.Node,
			uniqueConstituents *[]*ast.Node,
			cachedTypeMap map[*checker.Type]*ast.Node,
			forEachNodeType func(t *checker.Type, node *ast.Node),
		) bool {
			reportDuplicate := func(previous *ast.Node) {
				report(withFix, unionOrIntersection, buildDuplicateMessage(unionOrIntersection, ctx.SourceFile.Text()[previous.Pos():previous.End()]), constituentNode, previous)
			}

			for _, unique := range *uniqueConstituents {
				if isSameAstNode(unique, constituentNode) {
					reportDuplicate(unique)
					return true
				}
			}

			t := ctx.TypeChecker.GetTypeAtLocation(constituentNode)
			if utils.IsIntrinsicErrorType(t) {
				return false
			}

			if duplicatedPreviousNode, duplicatedPrevious := cachedTypeMap[t]; duplicatedPrevious {
				reportDuplicate(duplicatedPreviousNode)
				return true
			}

			if forEachNodeType != nil {
				forEachNodeType(t, constituentNode)
			}
			cachedTypeMap[t] = constituentNode
			*uniqueConstituents = append(*uniqueConstituents, constituentNode)

			var types []*ast.Node
			withoutParens := ast.SkipTypeParentheses(constituentNode)
			if unionOrIntersection == unionOrIntersection_Union && withoutParens.Kind == ast.KindUnionType {
				types = withoutParens.AsUnionTypeNode().Types.Nodes
			} else if unionOrIntersection == unionOrIntersection_Intersection && withoutParens.Kind == ast.KindIntersectionType {
				types = withoutParens.AsIntersectionTypeNode().Types.Nodes
			} else {
				return false
			}

			allPrevRemoved := true
			for i, constituent := range types {
				if !checkDuplicateRecursively(
					i < len(types)-1 || !allPrevRemoved,
					unionOrIntersection,
					constituent,
					uniqueConstituents,
					cachedTypeMap,
					forEachNodeType,
				) {
					allPrevRemoved = false
				}
			}
			return false
		}

		checkDuplicate := func(
			node *ast.Node,
			forEachNodeType func(
				constituentNodeType *checker.Type,
				constituentNode *ast.Node,
			),
		) {
			cachedTypeMap := map[*checker.Type]*ast.Node{}
			var uniqueConstituents []*ast.Node

			var unionOrIntersection unionOrIntersection
			var types []*ast.Node
			if node.Kind == ast.KindIntersectionType {
				unionOrIntersection = unionOrIntersection_Intersection
				types = node.AsIntersectionTypeNode().Types.Nodes
			} else if node.Kind == ast.KindUnionType {
				unionOrIntersection = unionOrIntersection_Union
				types = node.AsUnionTypeNode().Types.Nodes
			} else {
				panic(fmt.Sprintf("expected union or intersection, got %v", node.Kind))
			}

			for _, t := range types {
				checkDuplicateRecursively(
					true,
					unionOrIntersection,
					t,
					&uniqueConstituents,
					cachedTypeMap,
					forEachNodeType,
				)
			}
		}

		ruleListeners := make(rule.RuleListeners, 2)

		if !opts.IgnoreIntersections {
			ruleListeners[ast.KindIntersectionType] = func(node *ast.Node) {
				if unwindedParentType(node, ast.KindIntersectionType) != nil {
					return
				}
				checkDuplicate(node, nil)
			}
		}

		if !opts.IgnoreUnions {
			ruleListeners[ast.KindUnionType] = func(node *ast.Node) {
				if unwindedParentType(node, ast.KindUnionType) != nil {
					return
				}

				parent := node.Parent
				for parent.Kind == ast.KindParenthesizedType {
					parent = parent.Parent
				}

				checkDuplicate(node, func(constituentNodeType *checker.Type, constituentNode *ast.Node) {
					if !ast.IsParameterDeclaration(parent) {
						return
					}
					param := parent.AsParameterDeclaration()
					if param.QuestionToken == nil || ast.IsParameterPropertyDeclaration(parent, parent.Parent) {
						return
					}
					if utils.IsTypeFlagSet(constituentNodeType, checker.TypeFlagsUndefined) {
						report(true, unionOrIntersection_Union, buildUnnecessaryMessage(), constituentNode, nil)
					}
				})
				return
			}
		}

		return ruleListeners
	},
}
