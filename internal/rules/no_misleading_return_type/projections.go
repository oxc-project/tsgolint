package no_misleading_return_type

import (
	"slices"

	"github.com/microsoft/TypeScript/tsc/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

// A fresh literal cannot have been reordered by another reference.
func (c *mutationIndex) selectedElements(array *ast.Node, method string, args []*ast.Node) []*ast.Node {
	items, _ := c.arrayElements(array)
	n := len(items)
	switch {
	case n == 0:
		return nil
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
		test := singleExpression(fn)
		if test == nil || !ast.IsFunctionExpressionOrArrowFunction(fn) || !simpleParameters(fn) ||
			ast.GetFunctionFlags(fn)&(ast.FunctionFlagsAsync|ast.FunctionFlagsGenerator) != 0 {
			return nil
		}
		if test.Kind == ast.KindFalseKeyword {
			return items[:0]
		}
		if !ast.IsBinaryExpression(test) || len(fn.Parameters()) < 2 {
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
	if ref.Kind == ast.KindThisKeyword {
		if receivers := c.sources[ast.GetThisContainer(ref, false, false)]; len(receivers) == 1 {
			ref = receivers[0]
		}
	}
	target := c.initializer(ref)
	if writes := pass.mutations.Get(target); len(writes) > 0 {
		return c.afterWrite(ref, key, target, writes)
	}
	switch {
	case ast.IsObjectLiteralExpression(target):
		return c.literalProperty(target, key.Text())
	case ast.IsCallExpression(target) && len(c.contents[target]) == 1:
		item := c.contents[target][0]
		if item != unwrap(target.Expression()) {
			return item
		}
		if name, _ := pass.memberName(item); name == "map" || name == "slice" && len(target.Arguments()) == 0 {
			return pass.keyValue(item.Expression()).property(key.Text()).origin
		}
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
	items, _ := c.arrayElements(target)
	return elementAt(items, arrayIndex(key.Text()))
}

func (c *analysis) literalProperty(obj *ast.Node, name string) *ast.Node {
	tc := c.ctx.TypeChecker
	if p := tc.GetPropertyOfType(tc.GetTypeAtLocation(obj), name); p != nil {
		if d := p.ValueDeclaration(); d != nil && d.Parent == obj {
			switch d.Kind {
			case ast.KindPropertyAssignment:
				return d.Initializer()
			case ast.KindMethodDeclaration:
				return d
			}
		}
	}
	return nil
}

// An empty array can still acquire elements through push or unshift.
func (c *mutationIndex) arrayElements(node *ast.Node) ([]*ast.Node, bool) {
	if ast.IsArrayLiteralExpression(node) {
		return node.Elements(), true
	}
	if utils.IsRestParameterDeclaration(node) && len(c.arguments.Get(node)) == 1 {
		return c.contents[node], true
	}
	return nil, false
}

func elementAt(items []*ast.Node, i int) *ast.Node {
	if i >= 0 && i < len(items) && !utils.Some(items[:i+1], ast.IsSpreadElement) {
		return items[i]
	}
	return nil
}

func (c *analysis) accessName(node *ast.Node) *ast.Node {
	if !ast.IsElementAccessExpression(node) {
		return ast.GetElementOrPropertyAccessName(node)
	}
	key := c.initializer(node.AsElementAccessExpression().ArgumentExpression)
	if ast.IsStringOrNumericLiteralLike(key) {
		return key
	}
	return nil
}

// A read following a straight-line assignment observes its right-hand side.
func (c *analysis) assignedValue(ref, key *ast.Node) *ast.Node {
	if !ast.IsIdentifier(ref) {
		return nil
	}
	f := ref.FlowNodeData().FlowNode
	if f != nil && f.Flags&ast.FlowFlagsArrayMutation != 0 {
		f = f.Antecedent
	}
	if f == nil || f.Flags&ast.FlowFlagsAssignment == 0 {
		return nil
	}
	left := f.Node
	if ast.IsAccessExpression(left) {
		obj := c.initializer(ref)
		// A setter or proxy can ignore the assignment entirely.
		plain := ast.IsArrayLiteralExpression(obj) || utils.IsRestParameterDeclaration(obj) ||
			ast.IsObjectLiteralExpression(obj) && utils.Every(obj.Properties(), ast.IsPropertyAssignment)
		if !plain || key == nil || c.redefined.Has(obj) || c.initializer(left.Expression()) != obj {
			return nil
		}
		if name := c.accessName(left); name == nil || name.Text() != key.Text() {
			return nil
		}
	} else if key != nil || !ast.IsIdentifier(left) || c.localBinding(left) != c.localBinding(ref) {
		return nil
	}
	if ast.IsAssignmentExpression(left.Parent, true) {
		return left.Parent.AsBinaryExpression().Right
	}
	if ast.IsArrayLiteralExpression(left.Parent) && ast.IsAssignmentExpression(left.Parent.Parent, true) {
		if rhs := left.Parent.Parent.AsBinaryExpression().Right; ast.IsArrayLiteralExpression(rhs) {
			return elementAt(rhs.Elements(), slices.Index(left.Parent.Elements(), left))
		}
	}
	return nil
}

// Replay only writes that occur unconditionally before the read.
func (c *mutationIndex) afterWrite(ref, key, target *ast.Node, writes []*mutation) *ast.Node {
	if !ast.IsIdentifier(ref) {
		return nil
	}
	if v := c.assignedValue(ref, key); v != nil {
		return v
	}
	f := ref.FlowNodeData().FlowNode
	if isDeclarationFlow(f) && utils.Every(writes, func(m *mutation) bool {
		return variableScope(m.receiver) == variableScope(ref) &&
			(m.receiver.Pos() > ref.End() || len(m.values) == 1 && ast.IsNodeDescendantOf(ref, m.values[0]))
	}) {
		return c.initial.keyValue(target).property(key.Text()).origin
	}
	for _, m := range slices.Backward(writes) {
		access := m.receiver.Parent
		if f == nil || f.Node != access && f.Node != access.Parent ||
			!ast.IsAccessExpression(access) || c.initializer(m.receiver) != target {
			return nil
		}
		for f != nil && (f.Node == access || f.Node == access.Parent) {
			f = f.Antecedent
		}
	}
	if m := writes[0]; len(writes) == 1 && m.method == "set" && len(m.values) == 2 && sameKey(key, m.values[0]) {
		return m.values[1]
	}
	items, known := c.arrayElements(target)
	if !known || utils.Some(items, ast.IsSpreadElement) {
		return nil
	}
	items = slices.Clone(items)
	for _, m := range writes {
		if utils.Some(m.values, ast.IsSpreadElement) {
			return nil
		}
		switch m.method {
		case "push":
			items = append(items, m.values...)
		case "unshift":
			items = slices.Concat(m.values, items)
		case "shift":
			items = items[min(1, len(items)):]
		case "reverse":
			slices.Reverse(items)
		case "":
			if m.key == nil || len(m.values) != 1 || !ast.IsAssignmentExpression(m.receiver.Parent.Parent, true) {
				return nil
			}
			i := arrayIndex(m.key.Text())
			if i < 0 || i >= len(items) {
				return nil
			}
			items[i] = m.values[0]
		default:
			return nil
		}
	}
	return elementAt(items, arrayIndex(key.Text()))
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
