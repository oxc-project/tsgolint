package no_mixed_enums

import (
	"github.com/microsoft/TypeScript/tsc/shim/ast"
	"github.com/microsoft/TypeScript/tsc/shim/checker"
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
		getAllowedTypeForNode := func(node *ast.Node) allowedType {
			if utils.IsTypeFlagSet(ctx.TypeChecker.GetTypeAtLocation(node), checker.TypeFlagsStringLike) {
				return allowedTypeString
			}
			return allowedTypeNumber
		}
		getTypeFromImported := func(imported *ast.Node) (allowedType, bool) {
			symbol := ctx.TypeChecker.GetTypeAtLocation(imported).Symbol()
			if symbol == nil {
				return allowedTypeUnknown, false
			}
			valueDeclaration := symbol.ValueDeclaration()
			if valueDeclaration == nil || !ast.IsEnumDeclaration(valueDeclaration) || len(valueDeclaration.Members()) == 0 {
				return allowedTypeUnknown, false
			}
			return getAllowedTypeForNode(valueDeclaration.Members()[0]), true
		}
		getDesiredTypeForDefinition := func(node *ast.Node) allowedType {
			name := node.Name().Text()
			for current := node.Parent; current != nil; current = current.Parent {
				local := current.Locals().Get(name)
				if local == nil || !utils.IsSymbolFlagSet(local, ast.SymbolFlagsAlias) {
					continue
				}
				for _, declaration := range local.Declarations() {
					switch declaration.Kind {
					case ast.KindImportClause, ast.KindImportSpecifier, ast.KindNamespaceImport, ast.KindImportEqualsDeclaration:
						if typeFromImported, ok := getTypeFromImported(declaration); ok {
							return typeFromImported
						}
					}
				}
			}

			if symbol := ctx.TypeChecker.GetSymbolAtLocation(node.Name()); symbol != nil {
				for _, declaration := range symbol.Declarations() {
					if ast.IsEnumDeclaration(declaration) &&
						ast.GetSourceFileOfNode(declaration) == ctx.SourceFile &&
						declaration.Pos() < node.Pos() &&
						len(declaration.Members()) > 0 {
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
