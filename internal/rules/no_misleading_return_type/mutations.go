package no_misleading_return_type

import (
	"slices"

	"github.com/microsoft/TypeScript/tsc/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/collections"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

type mutation struct {
	receiver, key, call *ast.Node
	values              []*ast.Node
	method              string
}

type mutationIndex struct {
	*analysis
	conditional       bool
	pending           []*ast.Node
	budget            int
	refs              map[*ast.Node]*ast.Node
	bound             map[*ast.Node][]*ast.Node
	items             map[*ast.Node][]*ast.Node
	active, resolving collections.Set[*ast.Node]
	results           map[*ast.Node]*ast.Node
	factory           ast.NodeFactory
	spreads           map[*ast.Node]map[string]mutation
}

// Attribute writes to the arguments at each call, keeping repeated calls independent.
func (c *analysis) indexMutations() {
	c.mutations = &collections.MultiMap[*ast.Node, *mutation]{}
	i := mutationIndex{
		analysis: c,
		// Allow one full walk before charging for repeated calls and copies.
		budget:  c.ctx.SourceFile.NodeCount + (1 << 16),
		refs:    make(map[*ast.Node]*ast.Node),
		results: make(map[*ast.Node]*ast.Node),
		spreads: make(map[*ast.Node]map[string]mutation),
		bound:   make(map[*ast.Node][]*ast.Node),
		items:   make(map[*ast.Node][]*ast.Node),
	}
	c.ctx.SourceFile.ForEachChild(i.visit)
	// Functions not called directly may still change captured variables.
	for len(i.pending) > 0 {
		fn := i.pending[0]
		i.pending = i.pending[1:]
		if _, called := i.results[fn]; !called {
			i.results[fn] = nil
			fn.ForEachChild(i.visit)
		}
	}
}

func (c *mutationIndex) spend(n int) bool {
	c.budget -= n
	c.uncertain = c.budget < 0
	return !c.uncertain
}

func (c *mutationIndex) visit(node *ast.Node) bool {
	if !c.spend(1) {
		return true
	}
	if ast.IsFunctionLikeDeclaration(node) {
		if _, called := c.results[node]; node.Body() != nil && !called {
			c.pending = append(c.pending, node)
		}
		name := node.Name()
		return name != nil && ast.IsComputedPropertyName(name) && name.ForEachChild(c.visit)
	}
	switch node.Kind {
	case ast.KindBinaryExpression:
		if ast.IsDestructuringAssignment(node) {
			b := node.AsBinaryExpression()
			return c.visit(b.Right) || c.visit(b.Left)
		}
	case ast.KindArrayLiteralExpression:
		if !utils.Some(node.Elements(), ast.IsSpreadElement) {
			items := make([]*ast.Node, len(node.Elements()))
			for i, e := range node.Elements() {
				c.visit(e)
				items[i] = c.value(e)
			}
			c.items[node] = items
			return false
		}
	case ast.KindCallExpression, ast.KindNewExpression:
		delete(c.items, node)
		v := c.call(node)
		if v != nil && ast.IsArrayLiteralExpression(v) && (ast.IsReturnStatement(v.Parent) || ast.IsArrowFunction(v.Parent)) {
			c.items[node] = c.items[v]
			v = node
		}
		c.refs[node] = v
		return false
	}
	if node.ForEachChild(c.visit) {
		return true
	}
	switch node.Kind {
	case ast.KindSpreadAssignment:
		c.spreads[node] = c.fields(c.value(node.Expression()), nil)
	case ast.KindComputedPropertyName:
		c.refs[node] = c.value(node.Expression())
	case ast.KindPropertyAssignment:
		c.refs[node] = c.value(node.Initializer())
	case ast.KindShorthandPropertyAssignment:
		c.refs[node] = c.value(node.Name())
	case ast.KindVariableDeclaration:
		if ast.IsVariableDeclarationList(node.Parent) && ast.IsForOfStatement(node.Parent.Parent) {
			obj := c.value(node.Parent.Parent.Expression())
			items := c.items[obj]
			if len(items) == 1 {
				c.refs[node] = c.value(items[0])
			} else {
				c.items[node] = []*ast.Node{obj}
			}
		} else if node.Initializer() != nil {
			c.bind(node, c.value(node.Initializer()))
		}
	case ast.KindIdentifier, ast.KindPropertyAccessExpression, ast.KindElementAccessExpression:
		write := ast.GetAssignmentTarget(node)
		if (ast.IsIdentifier(node) && write == nil) || c.skipped(node) {
			return false
		}
		if write == nil && ast.IsDeleteExpression(node.Parent) {
			write = node.Parent
		}
		var val *ast.Node
		if write != nil && (ast.IsAssignmentExpression(write, true) || ast.IsLogicalOrCoalescingAssignmentExpression(write)) {
			val = c.value(write.AsBinaryExpression().Right)
			if ast.IsArrayLiteralExpression(node.Parent) {
				array := val
				val = elementAt(c.items[array], slices.Index(node.Parent.Elements(), node))
				if val == nil {
					c.escape(array)
				}
			}
		}
		c.access(node, write, val)
	}
	return false
}

func (c *mutationIndex) accessKey(node *ast.Node) *ast.Node {
	if ast.IsElementAccessExpression(node) {
		if v := c.value(node.AsElementAccessExpression().ArgumentExpression); ast.IsStringOrNumericLiteralLike(v) {
			return v
		}
		return nil
	}
	return ast.GetElementOrPropertyAccessName(node)
}

func (c *mutationIndex) access(node, write, val *ast.Node) {
	if !ast.IsAccessExpression(node) {
		if s := c.localBinding(node); s != nil && val != nil {
			d := s.ValueDeclaration()
			if c.conditional {
				c.items[d] = []*ast.Node{c.refs[d], val}
				val = nil
			}
			c.refs[d] = val
		}
		return
	}
	obj := c.value(node.Expression())
	key := c.accessKey(node)
	if key != nil {
		if s := c.propertySymbol(obj, key.Text()); s != nil {
			if get := ast.GetDeclarationOfKind(s, ast.KindGetAccessor); write == nil && get != nil {
				c.refs[node] = c.invoke(get, obj, nil)
			} else if set := ast.GetDeclarationOfKind(s, ast.KindSetAccessor); write != nil && set != nil {
				c.invoke(set, obj, []*ast.Node{val})
			}
		}
	}
	if write != nil {
		m := mutation{receiver: obj, key: key}
		if val != nil {
			m.values = []*ast.Node{val}
		}
		if ast.IsLogicalOrCoalescingAssignmentExpression(write) && key != nil {
			m.values = append(m.values, c.property(obj, key.Text()))
		}
		c.write(m)
	}
}

func (c *mutationIndex) skipped(n *ast.Node) bool {
	c.conditional = false
	for p := n.Parent; p != nil && !ast.IsFunctionLike(p); p = p.Parent {
		if ast.IsSwitchStatement(p) || ast.IsIterationStatement(p, false) && !ast.IsForOfStatement(p) {
			c.conditional = true
			break
		}
		if ast.IsIfStatement(p) && !ast.IsNodeDescendantOf(n, p.AsIfStatement().Expression) {
			_, known := c.condition(p.AsIfStatement().Expression)
			c.conditional = !known
			break
		}
	}
	for utils.IsAccessExpression(n) || ast.IsNewExpression(n) {
		n = unwrap(n.Expression())
	}
	data := n.FlowNodeData()
	return data != nil && c.unreachable(data.FlowNode)
}

func (c *mutationIndex) unreachable(f *ast.FlowNode) bool {
	for ; f != nil; f = f.Antecedent {
		if isDeclarationFlow(f) {
			continue
		}
		if f.Flags&ast.FlowFlagsBranchLabel != 0 {
			for edge := f.Antecedents; edge != nil; edge = edge.Next {
				if !c.spend(1) || !c.unreachable(edge.Flow) {
					return false
				}
			}
			return true
		}
		if f.Flags&ast.FlowFlagsCondition == 0 {
			return f.Flags&ast.FlowFlagsUnreachable != 0
		}
		if v, ok := c.condition(f.Node); !ok {
			c.conditional = true
		} else if v != (f.Flags&ast.FlowFlagsTrueCondition != 0) {
			return true
		}
	}
	return false
}

func (c *mutationIndex) condition(n *ast.Node) (bool, bool) {
	n = c.value(n)
	if !c.resolving.AddIfAbsent(n) {
		return false, false
	}
	defer c.resolving.Delete(n)
	if ast.IsPrefixUnaryExpression(n) && n.AsPrefixUnaryExpression().Operator == ast.KindExclamationToken {
		v, ok := c.condition(n.AsPrefixUnaryExpression().Operand)
		return !v, ok
	}
	if ast.IsBinaryExpression(n) {
		b := n.AsBinaryExpression()
		if op := b.OperatorToken.Kind; op == ast.KindEqualsEqualsEqualsToken || op == ast.KindExclamationEqualsEqualsToken {
			x, y := c.value(b.Left), c.value(b.Right)
			equal := op == ast.KindEqualsEqualsEqualsToken
			switch {
			case ast.IsBooleanLiteral(x) && ast.IsBooleanLiteral(y):
				return (x.Kind == y.Kind) == equal, true
			case ast.IsStringOrNumericLiteralLike(x) && ast.IsStringOrNumericLiteralLike(y):
				return sameKey(x, y) == equal, true
			case ast.IsAssignmentPattern(x) && ast.IsAssignmentPattern(y) &&
				(x != y || x.Parent == nil || ast.IsVariableDeclaration(x.Parent) && ast.IsSourceFile(variableScope(x))):
				return (x == y) == equal, true
			}
		}
	}
	return n.Kind == ast.KindTrueKeyword, ast.IsBooleanLiteral(n)
}

func (c *mutationIndex) write(m mutation) {
	obj := m.receiver
	if obj == nil || ast.IsBindingElement(obj) && obj.AsBindingElement().DotDotDotToken != nil {
		return
	}
	if c.conditional && len(m.values) > 0 {
		// A conditional copy of the original property leaves both branches equal.
		if m.key != nil && len(m.values) == 1 && ast.IsObjectLiteralExpression(obj) &&
			!c.mutations.Has(obj) && c.literalMember(obj, m.key.Text()) == m.values[0] {
			return
		}
		m.key = nil
		m.method = ""
	}
	_, known := c.items[obj]
	plain := ast.IsAssignmentPattern(obj) || ast.IsNewExpression(obj) || known && !ast.IsVariableDeclaration(obj)
	if !plain {
		c.escape(obj)
		return
	}
	c.mutations.Add(obj, &m)
	if list := c.items[obj]; list != nil && !c.redefined.Has(obj) {
		c.items[obj] = c.updateArray(list, m)
		if c.conditional || c.items[obj] == nil {
			c.items[obj] = nil
			m.values = slices.Concat(list, m.values)
		}
	}
}

// An unknown callee may change any object reachable from its arguments.
func (c *mutationIndex) escape(nodes ...*ast.Node) {
	var seen collections.Set[*ast.Node]
	var visit func(*ast.Node) bool
	visit = func(node *ast.Node) bool {
		if node == nil || !seen.AddIfAbsent(node) {
			return false
		}
		if v := c.value(node); v != node {
			return visit(v)
		}
		if ast.IsAssignmentPattern(node) || ast.IsNewExpression(node) || c.mutations.Has(node) {
			c.mutations.Add(node, nil)
			for _, m := range c.mutations.Get(node) {
				if m != nil {
					utils.Some(m.values, visit)
				}
			}
		}
		items := c.items[node]
		utils.Some(items, visit)
		if items != nil && !ast.IsAssignmentPattern(node) {
			return false
		}
		switch node.Kind {
		case ast.KindPropertyAccessExpression, ast.KindElementAccessExpression:
			visit(node.Expression())
		case ast.KindIdentifier, ast.KindParameter, ast.KindThisKeyword, ast.KindVariableDeclaration:
			return false
		case ast.KindBindingElement:
			visit(ast.GetRootDeclaration(node))
			fallthrough
		case ast.KindPropertyAssignment:
			visit(node.Initializer())
		case ast.KindArrowFunction, ast.KindFunctionExpression, ast.KindFunctionDeclaration, ast.KindMethodDeclaration:
			visitReturns(node.Body(), visit)
		default:
			node.ForEachChild(visit)
		}
		return false
	}
	utils.Some(nodes, visit)
}
