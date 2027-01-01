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
	conditional               bool
	effects                   collections.MultiMap[*ast.Node, *ast.Node]
	budget                    int
	refs                      map[*ast.Node]*ast.Node
	bound                     map[*ast.Node][]*ast.Node
	items                     map[*ast.Node][]*ast.Node
	active, called, resolving collections.Set[*ast.Node]
}

// Attribute writes to the arguments at each call, keeping repeated calls independent.
func (c *analysis) indexMutations() {
	i := mutationIndex{
		analysis: c, effects: c.effects, budget: 1 << 16,
		refs: make(map[*ast.Node]*ast.Node), bound: make(map[*ast.Node][]*ast.Node), items: make(map[*ast.Node][]*ast.Node),
	}
	c.effects.M = nil
	i.scan(nil)
	// Uncalled functions can still write captured bindings.
	for _, fn := range c.functions {
		if !i.called.Has(fn) {
			i.scan(fn)
		}
	}
}

// Bound repeated invocations and branches in large call graphs.
func (c *mutationIndex) spend(n int) bool {
	c.budget -= n
	c.uncertain = c.budget < 0
	return !c.uncertain
}

func (c *mutationIndex) scan(fn *ast.Node) {
	c.called.Add(fn)
	for _, node := range c.effects.Get(fn) {
		if !c.spend(1) {
			return
		}
		c.conditional = false
		if c.skipped(node) {
			continue
		}
		switch node.Kind {
		case ast.KindArrayLiteralExpression:
			// An empty array is known. A nil slice means its contents are unknown.
			if !utils.Some(node.Elements(), ast.IsSpreadElement) {
				c.items[node] = utils.Map(node.Elements(), c.value)
				if len(node.Elements()) == 0 {
					c.items[node] = []*ast.Node{}
				}
			}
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
		case ast.KindCallExpression, ast.KindNewExpression:
			delete(c.items, node)
			v := c.call(node)
			if v != nil && ast.IsArrayLiteralExpression(v) && (ast.IsReturnStatement(v.Parent) || ast.IsArrowFunction(v.Parent)) {
				c.items[node] = c.items[v]
				v = node
			}
			c.refs[node] = v
		default:
			write := ast.GetAssignmentTarget(node)
			if write == nil && ast.IsDeleteExpression(node.Parent) {
				write = node.Parent
			}
			var val *ast.Node
			if write != nil && (ast.IsAssignmentExpression(write, true) || ast.IsLogicalOrCoalescingAssignmentExpression(write)) {
				val = c.value(write.AsBinaryExpression().Right)
				if ast.IsArrayLiteralExpression(node.Parent) {
					// Snapshot the right side before the first write in a swap.
					if ast.IsArrayLiteralExpression(val) && node == node.Parent.Elements()[0] && val == unwrap(write.AsBinaryExpression().Right) {
						c.items[val] = utils.Map(val.Elements(), c.value)
					}
					items, i := c.items[val], slices.Index(node.Parent.Elements(), node)
					if i < 0 || i >= len(items) {
						c.escape(val)
						val = nil
					} else {
						val = items[i]
					}
				}
			}
			c.access(node, write, val)
		}
	}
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
	key := ast.GetElementOrPropertyAccessName(node)
	if ast.IsElementAccessExpression(node) {
		if arg := c.value(node.AsElementAccessExpression().ArgumentExpression); ast.IsStringOrNumericLiteralLike(arg) {
			key = arg
		}
	}
	if ast.IsComputedPropertyName(node.Parent) && ast.IsObjectLiteralExpression(obj) && utils.Every(obj.Properties(), ast.IsPropertyAssignment) {
		c.computed[node] = c.value(node)
	}
	if key != nil {
		tc := c.ctx.TypeChecker
		if s := tc.GetPropertyOfType(tc.GetTypeAtLocation(obj), key.Text()); s != nil {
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
		if ast.IsLogicalOrCoalescingAssignmentExpression(write) && ast.IsArrayLiteralExpression(obj) {
			m.key = nil
		}
		c.write(m)
	}
}

func (c *mutationIndex) skipped(n *ast.Node) bool {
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
	if ast.IsVariableDeclaration(n) {
		n = n.Name()
	}
	for ast.IsCallExpression(n) || ast.IsNewExpression(n) || ast.IsAccessExpression(n) {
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
			if ast.IsBooleanLiteral(x) && ast.IsBooleanLiteral(y) {
				return (x.Kind == y.Kind) == (op == ast.KindEqualsEqualsEqualsToken), true
			}
			if ast.IsStringOrNumericLiteralLike(x) && ast.IsStringOrNumericLiteralLike(y) {
				return sameKey(x, y) == (op == ast.KindEqualsEqualsEqualsToken), true
			}
			if ast.IsAssignmentPattern(x) && ast.IsAssignmentPattern(y) && (x != y || ast.IsVariableDeclaration(x.Parent) && ast.IsSourceFile(variableScope(x))) {
				return (x == y) == (op == ast.KindEqualsEqualsEqualsToken), true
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
		if m.key != nil && len(m.values) == 1 && m.values[0] != nil && ast.IsObjectLiteralExpression(obj) &&
			!c.mutations.Has(obj) && c.literalMember(obj, m.key.Text()) == m.values[0] {
			return
		}
		m.key = nil
		m.method = ""
	}
	_, known := c.items[obj]
	plain := ast.IsAssignmentPattern(obj) || ast.IsNewExpression(obj) || known && !ast.IsVariableDeclaration(obj)
	if !plain || m.method == "assign" && ast.IsObjectLiteralExpression(obj) && utils.Some(obj.Properties(), ast.IsSetAccessorDeclaration) {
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
		if v := c.value(node); v != nil && v != node {
			return visit(v)
		}
		if ast.IsAssignmentPattern(node) || ast.IsNewExpression(node) || len(c.mutations.Get(node)) != 0 {
			c.mutations.Add(node, nil)
			for _, m := range c.mutations.Get(node) {
				if m != nil {
					utils.Some(m.values, visit)
				}
			}
		}
		if items := c.items[node]; items != nil && !ast.IsAssignmentPattern(node) {
			return utils.Some(items, visit)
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
			if body := node.Body(); body != nil && ast.IsBlock(body) {
				ast.ForEachReturnStatement(body, func(stmt *ast.Node) bool { return visit(stmt.Expression()) })
			} else {
				visit(body)
			}
		default:
			node.ForEachChild(visit)
		}
		return false
	}
	utils.Some(nodes, visit)
}
