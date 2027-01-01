package no_misleading_return_type

import (
	"slices"

	"github.com/microsoft/TypeScript/tsc/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

// Only select elements when the bounds or predicate have a known result.
func (c *mutationIndex) selectedElements(items []*ast.Node, method string, args []*ast.Node) []*ast.Node {
	n := len(items)
	switch {
	case method == "slice" && items != nil:
		if start, end, ok := c.sliceBounds(method, args, n); ok && utils.Every(args, func(a *ast.Node) bool { return ast.IsPrimitiveLiteralValue(a, false) }) {
			return items[start:max(start, end)]
		}
	case n == 0:
		return nil
	case method == "pop" && !ast.IsSpreadElement(items[n-1]):
		return items[n-1:]
	case method == "shift" && !ast.IsSpreadElement(items[0]):
		return items[:1]
	case len(args) == 0 || utils.Some(items, ast.IsSpreadElement):
		return nil
	case method == "filter" || method == "find":
		fn := ast.SkipParentheses(args[0])
		test := singleExpression(fn)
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
	switch n.Kind {
	case ast.KindIdentifier:
		tc := c.ctx.TypeChecker
		s := utils.GetVariableSymbol(tc, n)
		if n.Text() == "arguments" && tc.IsArgumentsSymbol(s) {
			if fn := ast.GetThisContainer(n, false, false); ast.IsFunctionLikeDeclaration(fn) {
				return fn.Body()
			}
		}
		if s == nil || s.ValueDeclaration() == nil || ast.GetSourceFileOfNode(s.ValueDeclaration()) != c.ctx.SourceFile {
			return n
		}
		d := s.ValueDeclaration()
		if ast.IsFunctionDeclaration(d) || ast.IsDeclarationBindingElement(d) {
			return c.value(d)
		}
	case ast.KindThisKeyword:
		if ref := c.refs[ast.GetThisContainer(n, false, false)]; ref != nil {
			return c.value(ref)
		}
	case ast.KindBinaryExpression:
		b := n.AsBinaryExpression()
		if b.OperatorToken.Kind == ast.KindCommaToken || b.OperatorToken.Kind == ast.KindEqualsToken {
			return c.value(b.Right)
		}
	case ast.KindConditionalExpression:
		cond := n.AsConditionalExpression()
		if v, ok := c.condition(cond.Condition); ok {
			if v {
				return c.value(cond.WhenTrue)
			}
			return c.value(cond.WhenFalse)
		}
	case ast.KindPropertyAccessExpression, ast.KindElementAccessExpression:
		if key := ast.GetElementOrPropertyAccessName(n); key != nil {
			if ref := c.property(c.value(n.Expression()), key.Text()); ref != nil {
				return c.value(ref)
			}
		}
	}
	return n
}

// Destructuring reads each property once, even if the source later changes.
func (c *mutationIndex) bind(d, ref *ast.Node) {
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
		if v == nil || c.isGlobal(v, "undefined") {
			v = item.Initializer()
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
			if ast.IsObjectLiteralExpression(m.values[0]) {
				if getter := c.literalMember(m.values[0], "get"); getter != nil {
					return c.invoke(c.value(getter), target, nil)
				}
			}
			return nil
		}
	}
	return c.literalMember(target, name)
}

func (c *mutationIndex) literalMember(target *ast.Node, name string) *ast.Node {
	tc := c.ctx.TypeChecker
	sym := tc.GetPropertyOfType(tc.GetTypeAtLocation(target), name)
	if sym == nil || sym.ValueDeclaration() == nil {
		return nil
	}
	d := sym.ValueDeclaration()
	if d.Parent != target && !ast.IsPropertyDeclaration(d) {
		return nil
	}
	switch d.Kind {
	case ast.KindPropertyDeclaration:
		return d.Initializer()
	case ast.KindPropertyAssignment, ast.KindShorthandPropertyAssignment:
		return c.refs[d]
	case ast.KindMethodDeclaration:
		return d
	}
	return nil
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
	case "assign":
		if len(args) == 1 && ast.IsObjectLiteralExpression(args[0]) {
			for _, p := range args[0].Properties() {
				if !ast.IsPropertyAssignment(p) {
					return nil
				}
				items = c.updateArray(items, mutation{key: p.Name(), values: []*ast.Node{c.value(p.Initializer())}})
			}
			return items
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
