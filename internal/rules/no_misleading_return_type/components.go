package no_misleading_return_type

import (
	"cmp"

	"github.com/microsoft/TypeScript/tsc/shim/ast"
	"github.com/microsoft/TypeScript/tsc/shim/checker"
	"github.com/typescript-eslint/tsgolint/internal/collections"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

type componentReader func(*checker.Type) *checker.Type

func (c *analysis) checkType(node *ast.Node, returned []*checker.Type, async bool) {
	node = ast.SkipTypeParentheses(node)
	switch node.Kind {
	case ast.KindUnionType:
		c.checkUnion(node, returned, async)
	case ast.KindTypeOperator:
		if node.AsTypeOperatorNode().Operator == ast.KindReadonlyKeyword {
			c.checkType(node.Type(), returned, false)
		}
	case ast.KindArrayType:
		c.checkComponent(node.AsArrayTypeNode().ElementType, returned, c.arrayElement)
	case ast.KindTupleType:
		elements := node.AsTupleTypeNode().Elements.Nodes
		for i, element := range elements {
			if ast.IsNamedTupleMember(element) {
				if element.QuestionToken() != nil || element.AsNamedTupleMember().DotDotDotToken != nil {
					continue
				}
				element = element.Type()
			}
			c.checkComponent(element, returned, func(t *checker.Type) *checker.Type {
				if !t.IsTupleType() {
					return nil
				}
				if args := c.ctx.TypeChecker.GetTypeArguments(t); len(args) == len(elements) {
					return args[i]
				}
				return nil
			})
		}
	case ast.KindTypeLiteral:
		for _, member := range node.Members() {
			// Callers may write other values to a mutable property.
			if !ast.IsPropertySignatureDeclaration(member) || member.Type() == nil ||
				member.QuestionToken() != nil || ast.IsComputedPropertyName(member.Name()) ||
				!ast.HasSyntacticModifier(member, ast.ModifierFlagsReadonly) {
				continue
			}
			name := ast.GetPropertyNameForPropertyNameNode(member.Name())
			c.checkComponent(member.Type(), returned, func(t *checker.Type) *checker.Type {
				return c.ctx.TypeChecker.GetTypeOfPropertyOfType(t, name)
			})
		}
	case ast.KindTypeReference:
		c.checkTypeArguments(node, returned)
	}
}

func (c *analysis) arrayElement(t *checker.Type) *checker.Type {
	tc := c.ctx.TypeChecker
	if checker.Checker_isArrayOrTupleType(tc, t) {
		return tc.GetNumberIndexType(t)
	}
	return nil
}

func (c *analysis) checkTypeArguments(node *ast.Node, returned []*checker.Type) {
	if len(node.TypeArguments()) == 0 {
		return
	}
	tc := c.ctx.TypeChecker
	symbol := tc.GetSymbolAtLocation(node.AsTypeReferenceNode().TypeName)
	declared := tc.GetTypeAtLocation(node)
	if symbol == nil || !utils.IsTypeReference(declared) {
		return
	}
	// An alias can reorder or drop type arguments.
	target := declared.Target()
	if tc.GetDeclaredTypeOfSymbol(symbol) != target || target.ObjectFlags()&checker.ObjectFlagsClassOrInterface == 0 {
		return
	}
	// Local classes also carry the type parameters of the enclosing function.
	offset := len(target.AsInterfaceType().OuterTypeParameters())
	var builtin string
	if utils.IsSymbolFromDefaultLibrary(c.ctx.Program, symbol) {
		builtin = symbol.Name()
	}
	for i, argument := range node.TypeArguments() {
		c.checkComponent(argument, returned, func(t *checker.Type) *checker.Type {
			// Narrowing a bivariant argument may not narrow the declared type.
			if tc.IsTypeAssignableTo(declared, t) {
				return nil
			}
			if utils.IsTypeReference(t) && t.Target() == target {
				if args := tc.GetTypeArguments(t); offset+i < len(args) {
					return args[offset+i]
				}
			}
			switch builtin {
			case "Array", "ReadonlyArray", "ArrayLike":
				return c.arrayElement(t)
			case "PromiseLike":
				if utils.IsPromiseLike(c.ctx.Program, tc, t) {
					return tc.GetAwaitedType(t)
				}
			}
			return nil
		})
	}
}

func (c *analysis) checkComponent(node *ast.Node, returned []*checker.Type, read componentReader) {
	if !containsUnion(node) {
		return
	}
	types := make([]*checker.Type, 0, len(returned))
	for _, t := range returned {
		t = cmp.Or(c.ctx.TypeChecker.GetBaseConstraintOfType(t), t)
		for _, part := range utils.UnionTypeParts(t) {
			var seen collections.Set[*checker.Type]
			component := c.readComponent(part, read, &seen)
			if component == nil {
				return
			}
			types = append(types, component)
		}
	}
	c.checkConstituents(node, types, false)
}

func (c *analysis) readComponent(t *checker.Type, read componentReader, seen *collections.Set[*checker.Type]) *checker.Type {
	if result := read(t); result != nil {
		return result
	}
	var sources []*checker.Type
	switch {
	case t.IsIntersection():
		sources = t.Types()
	case utils.IsObjectType(t) && t.ObjectFlags()&checker.ObjectFlagsClassOrInterface != 0:
		sources = c.ctx.TypeChecker.GetBaseTypes(t)
	}
	// Multiple inheritance can reach the same branch through many paths.
	if len(sources) > 1 && !seen.AddIfAbsent(t) {
		return nil
	}
	for _, source := range sources {
		if result := c.readComponent(source, read, seen); result != nil {
			return result
		}
	}
	return nil
}
