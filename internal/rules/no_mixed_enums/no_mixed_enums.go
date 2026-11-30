package no_mixed_enums

import (
	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/checker"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

func buildMixedMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "mixed",
		Description: "Mixing number and string enums can be confusing.",
	}
}

type allowedType uint8

const (
	allowedTypeNumber allowedType = iota
	allowedTypeString
	allowedTypeUnknown
)

var NoMixedEnumsRule = rule.Rule{
	Name: "no-mixed-enums",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		getMemberType := func(node *ast.Node) allowedType {
			initializer := node.AsEnumMember().Initializer

			if initializer == nil {
				return allowedTypeNumber
			}

			switch initializer.Kind {
			case ast.KindNumericLiteral:
				return allowedTypeNumber
			case ast.KindStringLiteral, ast.KindNoSubstitutionTemplateLiteral, ast.KindTemplateExpression:
				return allowedTypeString
			case ast.KindBigIntLiteral,
				ast.KindTrueKeyword,
				ast.KindFalseKeyword,
				ast.KindNullKeyword,
				ast.KindRegularExpressionLiteral:
				return allowedTypeUnknown
			default:
				t := ctx.TypeChecker.GetTypeAtLocation(initializer)
				if utils.IsTypeFlagSet(t, checker.TypeFlagsStringLike) {
					return allowedTypeString
				}
				return allowedTypeNumber
			}
		}
		getDesiredTypeForDefinition := func(node *ast.Node) allowedType {
			if symbol := ctx.TypeChecker.GetSymbolAtLocation(node.Name()); symbol != nil {
				for _, declaration := range symbol.Declarations {
					if declaration == node {
						break
					}
					if ast.IsEnumDeclaration(declaration) && len(declaration.Members()) > 0 {
						return getMemberType(declaration.Members()[0])
					}
				}
			}

			return getMemberType(node.Members()[0])
		}
		return rule.RuleListeners{
			ast.KindEnumDeclaration: func(node *ast.Node) {
				enum := node.AsEnumDeclaration()

				if len(enum.Members.Nodes) == 0 {
					return
				}

				desiredType := getDesiredTypeForDefinition(node)
				if desiredType == allowedTypeUnknown {
					return
				}

				for _, member := range enum.Members.Nodes {
					currentType := getMemberType(member)
					if currentType == allowedTypeUnknown {
						return
					}

					if currentType != desiredType {
						init := member.AsEnumMember().Initializer
						if init == nil {
							init = member
						} else {
							init = ast.SkipParentheses(init)
						}
						ctx.ReportNode(init, buildMixedMessage())
						return
					}
				}
			},
		}
	},
}
