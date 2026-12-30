package no_misleading_return_type

import (
	"slices"
	"strconv"

	"github.com/microsoft/TypeScript/tsc/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

// A fresh literal cannot have been reordered by another reference.
func (c *mutationIndex) selectedElements(array *ast.Node, method string, args []*ast.Node) []*ast.Node {
	if !ast.IsArrayLiteralExpression(array) || len(array.Elements()) == 0 {
		return nil
	}
	items := array.Elements()
	n := len(items)
	switch {
	case method == "pop" && !ast.IsSpreadElement(items[n-1]):
		return items[n-1:]
	case method == "shift" && !ast.IsSpreadElement(items[0]):
		return items[:1]
	case len(args) == 0 || utils.Some(items, ast.IsSpreadElement):
		return nil
	case method == "slice":
		if start, end, ok := c.initial.sliceBounds(method, args, n); ok && utils.Every(args, func(a *ast.Node) bool { return ast.IsPrimitiveLiteralValue(a, false) }) {
			return items[start:max(start, end)]
		}
	case method == "filter" || method == "find":
		fn := ast.SkipParentheses(args[0])
		if !ast.IsFunctionExpressionOrArrowFunction(fn) || !simpleParameters(fn) ||
			ast.GetFunctionFlags(fn)&(ast.FunctionFlagsAsync|ast.FunctionFlagsGenerator) != 0 {
			return nil
		}
		test := singleExpression(fn.Body())
		if test != nil && test.Kind == ast.KindFalseKeyword {
			return items[:0]
		}
		if test == nil || !ast.IsBinaryExpression(test) || len(fn.Parameters()) < 2 {
			return nil
		}
		e := test.AsBinaryExpression()
		if e.OperatorToken.Kind == ast.KindEqualsEqualsEqualsToken && ast.IsNumericLiteral(e.Right) &&
			ast.IsIdentifier(e.Left) && c.localBinding(e.Left) == c.localBinding(fn.Parameters()[1].Name()) {
			if i := arrayIndex(e.Right.Text()); i >= 0 && i < n {
				return items[i : i+1]
			}
		}
	}
	return nil
}

// Prefer a single known source. Otherwise follow every possible element.
func (c *mutationIndex) projection(pass *analysis, node *ast.Node) *ast.Node {
	if ast.IsBindingElement(node) {
		return c.bindingValue(pass, node).origin
	}
	if !ast.IsAccessExpression(node) && !ast.IsCallExpression(node) && !ast.IsConditionalExpression(node) {
		return nil
	}
	if source := pass.keyValue(node).origin; source != nil {
		return source
	}
	var key, ref *ast.Node
	switch {
	case ast.IsAccessExpression(node):
		ref, key = node.Expression(), ast.GetElementOrPropertyAccessName(node)
	case ast.IsCallExpression(node) && ast.IsAccessExpression(node.Expression()) && len(node.Arguments()) == 1:
		callee, arg := node.Expression(), node.Arguments()[0]
		name, _ := pass.memberName(callee)
		if name == "at" && ast.IsNumericLiteral(arg) || name == "get" && ast.IsStringOrNumericLiteralLike(arg) {
			ref, key = callee.Expression(), arg
		}
	}
	if key == nil {
		return nil
	}
	target := c.initializer(ref)
	if s := c.localBinding(target); s != nil {
		target = s.ValueDeclaration()
	}
	writes := pass.mutations.Get(target)
	switch {
	case len(writes) == 1 && ast.IsIdentifier(ref):
		return c.afterWrite(ref, key, target, writes[0])
	case len(writes) > 0:
		return nil
	case ast.IsCallExpression(target) && len(c.contents[target]) == 1:
		item := c.contents[target][0]
		if item != unwrap(target.Expression()) {
			return item
		}
		if name, _ := pass.memberName(item); name == "map" || name == "slice" && len(target.Arguments()) == 0 {
			return pass.keyValue(item.Expression()).property(key.Text()).origin
		}
	case ast.IsParameterDeclaration(target) && len(c.arguments.Get(target)) == 1:
		return elementAt(c.contents[target], arrayIndex(key.Text()))
	case ast.IsNewExpression(target):
		args := target.Arguments()
		if len(args) != 1 || !c.isGlobal(target.Expression(), "Map") || !ast.IsArrayLiteralExpression(args[0]) {
			return nil
		}
		for _, pair := range slices.Backward(args[0].Elements()) {
			if !ast.IsArrayLiteralExpression(pair) || len(pair.Elements()) != 2 || !ast.IsStringOrNumericLiteralLike(pair.Elements()[0]) {
				return nil
			}
			if sameKey(key, pair.Elements()[0]) {
				return pair.Elements()[1]
			}
		}
	}
	return nil
}

func elementAt(items []*ast.Node, i int) *ast.Node {
	if i >= 0 && i < len(items) && !utils.Some(items[:i+1], ast.IsSpreadElement) {
		return items[i]
	}
	return nil
}

// A later replacement doesn't redirect an alias captured before the write.
func (c *mutationIndex) afterWrite(ref, key, target *ast.Node, m *mutation) *ast.Node {
	f := ref.FlowNodeData().FlowNode
	if f == nil {
		return nil
	}
	if isDeclarationFlow(f) && m.receiver.Pos() > ref.End() && variableScope(ref) == variableScope(m.receiver) {
		return c.initial.keyValue(target).property(key.Text()).origin
	}
	access := m.receiver.Parent
	if !ast.IsAccessExpression(access) || f.Node != access && f.Node != access.Parent {
		return nil
	}
	if m.key != nil && m.key.Text() == key.Text() && len(m.values) == 1 {
		value := m.values[0]
		if ast.IsArrayLiteralExpression(access.Parent) && ast.IsArrayLiteralExpression(value) {
			return elementAt(value.Elements(), slices.Index(access.Parent.Elements(), access))
		} else if ast.IsAssignmentExpression(access.Parent, true) {
			return value
		}
	}
	if !ast.IsCallExpression(f.Node) {
		return nil
	}
	name, _ := c.initial.memberName(access)
	if name == "set" && len(m.values) == 2 && sameKey(key, m.values[0]) {
		return m.values[1]
	}
	if name == "push" {
		return c.initial.keyValue(target).property(key.Text()).origin
	}
	if i := arrayIndex(key.Text()); name == "shift" && i >= 0 {
		return c.initial.keyValue(target).property(strconv.Itoa(i + 1)).origin
	}
	return nil
}

func sameKey(a, b *ast.Node) bool {
	return ast.IsStringOrNumericLiteralLike(b) && ast.IsNumericLiteral(a) == ast.IsNumericLiteral(b) && a.Text() == b.Text()
}

func (c *mutationIndex) bindingValue(pass *analysis, binding *ast.Node) keyValue {
	if !ast.IsBindingElement(binding) {
		if args := c.arguments.Get(binding); len(args) == 1 && args[0] != nil {
			return pass.keyValue(args[0])
		}
		if ast.IsVariableDeclaration(binding) && binding.Initializer() != nil {
			return pass.keyValue(binding.Initializer())
		}
		return keyValue{}
	}
	source := c.bindingValue(pass, binding.Parent.Parent)
	if source.kind == arrayValue && ast.IsArrayBindingPattern(binding.Parent) {
		return source.literal.at(slices.Index(binding.Parent.Elements(), binding))
	}
	if text, ok := ast.TryGetTextOfPropertyName(binding.PropertyNameOrName()); ok {
		return source.property(text)
	}
	return keyValue{}
}
