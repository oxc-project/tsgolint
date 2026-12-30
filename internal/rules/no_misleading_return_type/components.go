package no_misleading_return_type

import (
	"github.com/microsoft/TypeScript/tsc/shim/ast"
	"github.com/microsoft/TypeScript/tsc/shim/checker"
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
				args := c.ctx.TypeChecker.GetTypeArguments(t)
				if len(args) != len(elements) {
					return nil
				}
				return args[i]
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
	// An alias can reorder or drop type arguments.
	if symbol == nil || !utils.IsTypeReference(declared) || tc.GetDeclaredTypeOfSymbol(symbol) != declared.Target() {
		return
	}
	target := declared.Target()
	if target.ObjectFlags()&checker.ObjectFlagsClassOrInterface == 0 {
		return
	}
	// Local classes also carry the type parameters of the enclosing function.
	offset := len(target.AsInterfaceType().OuterTypeParameters())
	var structural componentReader
	if utils.IsSymbolFromDefaultLibrary(c.ctx.Program, symbol) {
		switch symbol.Name() {
		case "Array", "ReadonlyArray", "ArrayLike":
			structural = c.arrayElement
		case "PromiseLike":
			structural = func(t *checker.Type) *checker.Type {
				if utils.IsPromiseLike(c.ctx.Program, tc, t) {
					return tc.GetAwaitedType(t)
				}
				return nil
			}
		}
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
			if structural != nil {
				return structural(t)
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
		if constraint := c.ctx.TypeChecker.GetBaseConstraintOfType(t); constraint != nil {
			t = constraint
		}
		for _, part := range utils.UnionTypeParts(t) {
			var seen utils.Set[*checker.Type]
			component := c.readComponent(part, read, &seen)
			if component == nil {
				return
			}
			types = append(types, component)
		}
	}
	if parts := constituents(types); len(parts) > 0 {
		c.checkType(node, parts, false)
	}
}

func (c *analysis) readComponent(t *checker.Type, read componentReader, seen *utils.Set[*checker.Type]) *checker.Type {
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
	if len(sources) > 1 {
		if seen.Has(t) {
			return nil
		}
		seen.Add(t)
	}
	for _, source := range sources {
		if result := c.readComponent(source, read, seen); result != nil {
			return result
		}
	}
	return nil
}
