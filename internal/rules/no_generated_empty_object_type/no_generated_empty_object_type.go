package no_generated_empty_object_type

import (
	"github.com/microsoft/TypeScript/tsc/shim/ast"
	"github.com/microsoft/TypeScript/tsc/shim/checker"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

var NoGeneratedEmptyObjectTypeRule = rule.Rule{
	Name: "no-generated-empty-object-type",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		isEmptyObjectPart := func(t *checker.Type) bool {
			if !utils.IsObjectType(t) {
				return false
			}
			target := t
			if checker.Type_objectFlags(t)&checker.ObjectFlagsReference != 0 {
				target = t.Target()
			}
			return checker.Type_objectFlags(target)&checker.ObjectFlagsClassOrInterface == 0 &&
				// A mapped type over generic keys, such as `Partial<T["row"]>`,
				// has no members until it is instantiated.
				!checker.Checker_isGenericMappedType(ctx.TypeChecker, t) &&
				len(checker.Checker_getPropertiesOfType(ctx.TypeChecker, t)) == 0 &&
				len(checker.Checker_getIndexInfosOfType(ctx.TypeChecker, t)) == 0 &&
				len(checker.Checker_getSignaturesOfType(ctx.TypeChecker, t, checker.SignatureKindCall)) == 0 &&
				len(checker.Checker_getSignaturesOfType(ctx.TypeChecker, t, checker.SignatureKindConstruct)) == 0 &&
				// Unresolved mapped types can have no members and accept number,
				// but reject string. Both primitives must be assignable to {}.
				checker.Checker_isTypeAssignableTo(ctx.TypeChecker, ctx.TypeChecker.GetNumberType(), t) &&
				checker.Checker_isTypeAssignableTo(ctx.TypeChecker, ctx.TypeChecker.GetStringType(), t)
		}
		isEmptyObjectType := func(t *checker.Type) bool {
			if utils.IsIntersectionType(t) {
				for _, part := range t.Types() {
					if !isEmptyObjectPart(part) {
						return false
					}
				}
				return true
			}
			return isEmptyObjectPart(t)
		}
		isInsideIntersection := func(node *ast.Node) bool {
			parent := node.Parent
			for parent != nil && (parent.Kind == ast.KindParenthesizedType || parent.Kind == ast.KindUnionType) {
				parent = parent.Parent
			}
			return parent != nil && parent.Kind == ast.KindIntersectionType
		}
		checkNode := func(node *ast.Node) {
			for _, t := range utils.UnionTypeParts(ctx.TypeChecker.GetTypeAtLocation(node)) {
				if isEmptyObjectType(t) {
					ctx.ReportNode(node, rule.RuleMessage{
						Id:          "noGeneratedEmptyObjectType",
						Description: "This type resolves to `{}`, the empty object type. This was likely not intentional.",
					})
					return
				}
			}
		}
		return rule.RuleListeners{
			ast.KindIntersectionType: func(node *ast.Node) {
				if !isInsideIntersection(node) {
					checkNode(node)
				}
			},
			ast.KindTypeReference: func(node *ast.Node) {
				if node.AsTypeReferenceNode().TypeArguments != nil && !ast.IsHeritageClause(node.Parent) && !isInsideIntersection(node) {
					checkNode(node)
				}
			},
		}
	},
}
