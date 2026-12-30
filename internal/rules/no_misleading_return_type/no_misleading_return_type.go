package no_misleading_return_type

import (
	"cmp"

	"github.com/microsoft/TypeScript/tsc/shim/ast"
	"github.com/microsoft/TypeScript/tsc/shim/checker"
	"github.com/typescript-eslint/tsgolint/internal/collections"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

func buildUnnecessaryTypeMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "unnecessaryType",
		Description: "No returned expression requires this type.",
	}
}

var NoMisleadingReturnTypeRule = rule.Rule{
	Name: "no-misleading-return-type",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		c := &analysis{ctx: ctx}
		return rule.RuleListeners{
			ast.KindFunctionDeclaration: c.checkFunction,
			ast.KindFunctionExpression:  c.checkFunction,
			ast.KindArrowFunction:       c.checkFunction,
			ast.KindMethodDeclaration:   c.checkFunction,
			ast.KindGetAccessor:         c.checkFunction,
		}
	},
}

type analysis struct {
	ctx                  rule.RuleContext
	baseClasses          utils.Set[*ast.Symbol]
	nonStatic, redefined utils.Set[*ast.Node]
	overloads            utils.Set[overloadKey]
	writes               map[*ast.Symbol]*ast.Node
	sources              map[*ast.Node][]*ast.Node
	targets              []mutation
	calls, elements      []*ast.Node
	arguments            collections.MultiMap[*ast.Node, *ast.Node]
	mutations            collections.MultiMap[*ast.Node, *mutation]
	keys                 map[*ast.Symbol]keyValue
}

func (c *analysis) checkFunction(node *ast.Node) {
	flags := ast.GetFunctionFlags(node)
	annotation := node.Type()
	if annotation == nil || node.Body() == nil || flags&ast.FunctionFlagsGenerator != 0 || !containsUnion(annotation) {
		return
	}

	async := flags&ast.FunctionFlagsAsync != 0
	if async {
		annotation = ast.SkipTypeParentheses(annotation)
		if !ast.IsTypeReferenceNode(annotation) || len(annotation.TypeArguments()) == 0 {
			return
		}
		symbol := c.ctx.TypeChecker.GetSymbolAtLocation(annotation.AsTypeReferenceNode().TypeName)
		if symbol == nil || symbol.Name() != "Promise" || !utils.IsSymbolFromDefaultLibrary(c.ctx.Program, symbol) {
			return
		}
		annotation = annotation.TypeArguments()[0]
	}
	if c.shouldSkipFunction(node) {
		return
	}
	if returned := c.returnedTypes(node, annotation, async); len(returned) > 0 {
		c.checkType(annotation, returned, async)
	}
}

func containsUnion(node *ast.Node) bool {
	return ast.IsUnionTypeNode(node) || node.ForEachChild(containsUnion)
}

func (c *analysis) resolve(t *checker.Type, async bool) *checker.Type {
	if async {
		return cmp.Or(c.ctx.TypeChecker.GetAwaitedType(t), t)
	}
	return t
}

func constituents(types []*checker.Type) []*checker.Type {
	parts := make([]*checker.Type, 0, len(types))
	for _, t := range types {
		for _, part := range utils.UnionTypeParts(t) {
			if utils.IsTypeFlagSet(part, checker.TypeFlagsAnyOrUnknown) {
				return nil
			}
			if !utils.IsTypeFlagSet(part, checker.TypeFlagsNever) {
				parts = append(parts, part)
			}
		}
	}
	// A call may have replaced a null initializer without widening its type.
	if utils.Every(parts, utils.HasNullableTypeFlags) {
		return nil
	}
	return parts
}

type typedNode struct {
	node *ast.Node
	typ  *checker.Type
}

func (c *analysis) checkUnion(node *ast.Node, returned []*checker.Type, async bool) {
	tc := c.ctx.TypeChecker
	members := make([]typedNode, 0, len(node.AsUnionTypeNode().Types.Nodes))
	var collect func(*ast.Node) bool
	collect = func(member *ast.Node) bool {
		member = ast.SkipTypeParentheses(member)
		if ast.IsUnionTypeNode(member) {
			return member.ForEachChild(collect)
		}
		t := c.resolve(tc.GetTypeAtLocation(member), async)
		if utils.IsTypeFlagSet(t, checker.TypeFlagsAnyOrUnknown) {
			return true
		}
		members = append(members, typedNode{member, t})
		return false
	}
	if collect(node) {
		return
	}

	// An object literal can need properties from several union members at once.
	var shared utils.Set[*checker.Type]
	union := c.resolve(tc.GetTypeAtLocation(node), async)
	for _, t := range returned {
		if utils.Some(members, func(m typedNode) bool { return tc.IsTypeAssignableTo(t, m.typ) }) {
			continue
		}
		if !utils.IsObjectType(t) || !tc.IsTypeAssignableTo(t, union) {
			return
		}
		shared.Add(t)
	}

	for _, member := range members {
		// Removing a literal from 'a' | string would not narrow the union.
		equivalent, subsumed := false, false
		for _, other := range members {
			if member.node == other.node || !tc.IsTypeAssignableTo(member.typ, other.typ) {
				continue
			}
			if !tc.IsTypeAssignableTo(other.typ, member.typ) {
				subsumed = true
				break
			}
			equivalent = true
		}
		if subsumed {
			continue
		}

		accepted := utils.Filter(returned, func(t *checker.Type) bool {
			// Widening can introduce undefined properties that an index signature rejects.
			return tc.IsTypeAssignableTo(t, member.typ) ||
				tc.IsTypeAssignableTo(tc.GetWidenedType(t), member.typ) ||
				(shared.Has(t) && declaresPropertyOf(tc, member.typ, t))
		})
		if len(accepted) == 0 {
			c.ctx.ReportNode(member.node, buildUnnecessaryTypeMessage())
		} else if !equivalent {
			c.checkType(member.node, accepted, false)
		}
	}
}

func declaresPropertyOf(tc *checker.Checker, member, object *checker.Type) bool {
	return utils.SomeUnionTypePart(member, func(part *checker.Type) bool {
		return len(tc.GetIndexInfosOfType(part)) > 0 || utils.Some(tc.GetPropertiesOfType(object), func(property *ast.Symbol) bool {
			return tc.GetPropertyOfType(part, property.Name()) != nil
		})
	})
}
