package no_misleading_return_type

import (
	"cmp"
	"maps"
	"slices"

	"github.com/microsoft/TypeScript/tsc/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

// Only select elements when the bounds or predicate have a known result.
func (c *mutationIndex) selectedElements(items []*ast.Node, method string, args []*ast.Node) []*ast.Node {
	n := len(items)
	switch {
	case method == "slice" && items != nil && utils.Every(args, func(a *ast.Node) bool { return ast.IsPrimitiveLiteralValue(a, false) }):
		if start, end, ok := c.sliceBounds(method, args, n); ok {
			return items[start:max(start, end)]
		}
	case n > 0 && len(args) > 0 && (method == "filter" || method == "find"):
		fn := ast.SkipParentheses(args[0])
		test := functionExpression(fn, false)
		if test == nil || !ast.IsFunctionExpressionOrArrowFunction(fn) || !simpleParameters(fn) ||
			ast.GetFunctionFlags(fn)&(ast.FunctionFlagsAsync|ast.FunctionFlagsGenerator) != 0 {
			return nil
		}
		if method == "filter" && test.Kind == ast.KindTrueKeyword {
			return items
		}
		if test.Kind == ast.KindFalseKeyword {
			return items[:0]
		}
		if !ast.IsBinaryExpression(test) || len(fn.Parameters()) < 2 {
			return nil
		}
		e := test.AsBinaryExpression()
		if e.OperatorToken.Kind == ast.KindEqualsEqualsEqualsToken && ast.IsNumericLiteral(e.Right) &&
			ast.IsIdentifier(e.Left) && utils.GetDeclaration(c.ctx.TypeChecker, e.Left) == fn.Parameters()[1] {
			if i := arrayIndex(e.Right.Text()); i >= 0 && i < n {
				return items[i : i+1]
			}
		}
	}
	return nil
}

func (c *mutationIndex) value(n *ast.Node) *ast.Node {
	if n == nil {
		return nil
	}
	n = unwrap(n)
	if !c.resolving.AddIfAbsent(n) {
		return n
	}
	defer c.resolving.Delete(n)
	if ref := c.refs[n]; ref != nil && !ast.IsFunctionLikeDeclaration(n) {
		return c.value(ref)
	}
	var ref *ast.Node
	switch n.Kind {
	case ast.KindIdentifier:
		tc := c.ctx.TypeChecker
		if n.Text() == "arguments" && tc.IsArgumentsSymbol(utils.GetVariableSymbol(tc, n)) {
			if fn := ast.GetThisContainer(n, false, false); ast.IsFunctionLikeDeclaration(fn) {
				return fn.Body()
			}
		}
		if s := c.localBinding(n); s != nil {
			ref = s.ValueDeclaration()
		}
	case ast.KindThisKeyword:
		ref = c.refs[ast.GetThisContainer(n, false, false)]
	case ast.KindBinaryExpression:
		b := n.AsBinaryExpression()
		if b.OperatorToken.Kind == ast.KindCommaToken || b.OperatorToken.Kind == ast.KindEqualsToken {
			ref = b.Right
		}
	case ast.KindConditionalExpression:
		cond := n.AsConditionalExpression()
		if v, ok := c.condition(cond.Condition); ok {
			ref = cond.WhenFalse
			if v {
				ref = cond.WhenTrue
			}
		}
	case ast.KindPropertyAccessExpression, ast.KindElementAccessExpression:
		if key := c.accessKey(n); key != nil {
			ref = c.property(c.value(n.Expression()), key.Text())
		}
	}
	return cmp.Or(c.value(ref), n)
}

// Destructuring reads each property once, even if the source later changes.
func (c *mutationIndex) bind(d, ref *ast.Node) {
	if ref == nil || c.isGlobal(ref, "undefined") {
		ref = c.value(d.Initializer())
	}
	c.refs[d] = ref
	if ref == nil || !ast.IsBindingPattern(d.Name()) {
		return
	}
	for i, item := range d.Name().Elements() {
		if !ast.IsBindingElement(item) || item.AsBindingElement().DotDotDotToken != nil {
			continue
		}
		var v *ast.Node
		if ast.IsArrayBindingPattern(d.Name()) {
			v = elementAt(c.items[ref], i)
		} else if name, ok := ast.TryGetTextOfPropertyName(item.PropertyNameOrName()); ok {
			v = c.property(ref, name)
		}
		c.bind(item, c.value(v))
	}
}

func (c *mutationIndex) property(target *ast.Node, name string) *ast.Node {
	if list := c.items[target]; list != nil && !c.redefined.Has(target) {
		return elementAt(list, arrayIndex(name))
	}
	if ast.IsNewExpression(target) && c.isGlobal(target.Expression(), "Proxy") {
		return nil
	}
	for _, m := range slices.Backward(c.mutations.Get(target)) {
		if m == nil || m.key == nil {
			return nil
		}
		if m.key.Text() == name {
			if len(m.values) != 1 {
				return nil
			}
			if !c.redefined.Has(target) {
				return m.values[0]
			}
			if getter := c.literalMember(m.values[0], "get"); getter != nil {
				return c.invoke(c.value(getter), target, nil)
			}
			return nil
		}
	}
	return c.literalMember(target, name)
}

func (c *mutationIndex) propertySymbol(target *ast.Node, name string) *ast.Symbol {
	if target.Parent == nil {
		return nil
	}
	tc := c.ctx.TypeChecker
	return tc.GetPropertyOfType(tc.GetTypeAtLocation(target), name)
}

func (c *mutationIndex) literalMember(target *ast.Node, name string) *ast.Node {
	sym := c.propertySymbol(target, name)
	if sym == nil || sym.ValueDeclaration() == nil {
		return nil
	}
	d := sym.ValueDeclaration()
	if ast.IsPropertyDeclaration(d) {
		return d.Initializer()
	}
	if d.Parent != target {
		return nil
	}
	if ast.IsMethodDeclaration(d) {
		return d
	}
	return c.refs[d]
}

// A shallow copy keeps the current references even if the source is reassigned.
func (c *mutationIndex) fields(obj, fn *ast.Node) map[string]mutation {
	if obj == nil || !ast.IsObjectLiteralExpression(obj) || fn != nil && !ast.IsNodeDescendantOf(obj, fn) ||
		c.redefined.Has(obj) || !c.spend(len(obj.Properties())+len(c.mutations.Get(obj))) {
		return nil
	}
	fields := make(map[string]mutation, len(obj.Properties()))
	for _, p := range obj.Properties() {
		if ast.IsSpreadAssignment(p) {
			spread := c.spreads[p]
			if spread == nil || !c.spend(len(spread)) {
				return nil
			}
			maps.Copy(fields, spread)
			continue
		}
		key := p.Name()
		if ast.IsComputedPropertyName(key) {
			key = c.refs[key]
			if key == nil || !ast.IsStringOrNumericLiteralLike(key) {
				return nil
			}
		}
		v := c.refs[p]
		if fn == nil && ast.IsGetAccessorDeclaration(p) {
			v = cmp.Or(c.invoke(p, obj, nil), p)
		}
		if v == nil {
			return nil
		}
		fields[key.Text()] = mutation{key: key, values: []*ast.Node{v}}
	}
	for _, m := range c.mutations.Get(obj) {
		if m == nil || m.key == nil || len(m.values) != 1 {
			return nil
		}
		fields[m.key.Text()] = *m
	}
	return fields
}

func (c *mutationIndex) updateArray(items []*ast.Node, m mutation) []*ast.Node {
	if !c.spend(len(items) + len(m.values)) {
		return nil
	}
	items = slices.Clone(items)
	args := m.values
	switch m.method {
	case "pop":
		return items[:max(0, len(items)-1)]
	case "push":
		return append(items, args...)
	case "unshift":
		return slices.Concat(args, items)
	case "shift":
		return items[min(len(items), 1):]
	case "reverse":
		slices.Reverse(items)
		return items
	case "splice":
		n := min(len(args), 2)
		if i, end, ok := c.sliceBounds(m.method, args[:n], len(items)); ok {
			c.items[m.call] = slices.Clone(items[i:end])
			return slices.Replace(items, i, end, args[n:]...)
		}
	case "":
		if m.key != nil && ast.IsStringOrNumericLiteralLike(m.key) && len(args) == 1 {
			if i := arrayIndex(m.key.Text()); i >= 0 && i < len(items) {
				items[i] = args[0]
				return items
			}
		}
	}
	return nil
}

func elementAt(items []*ast.Node, i int) *ast.Node {
	if i >= 0 && i < len(items) && items[i] != nil && !ast.IsSpreadElement(items[i]) {
		return items[i]
	}
	return nil
}

func sameKey(a, b *ast.Node) bool {
	return ast.IsStringOrNumericLiteralLike(b) && ast.IsNumericLiteral(a) == ast.IsNumericLiteral(b) && a.Text() == b.Text()
}
