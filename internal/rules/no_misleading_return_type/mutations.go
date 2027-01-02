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
	looping           bool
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
			i.conditional = false
			fn.ForEachChild(i.visit)
		}
	}
}

func (c *mutationIndex) spend(n int) bool {
	c.budget -= n
	c.uncertain = c.budget < 0
	return !c.uncertain
}

func (c *mutationIndex) eval(n *ast.Node) *ast.Node {
	c.visit(n)
	return c.value(n)
}

// Returning true stops the remaining statements in this block.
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
	// A later iteration can change a condition that was false on the first pass.
	loop := ast.IsIterationStatement(node, false)
	if loop || ast.IsSwitchStatement(node) || ast.IsCatchClause(node) || ast.IsOptionalChain(node) ||
		ast.IsNullishCoalesce(node) || ast.IsBindingElement(node) ||
		ast.IsLogicalOrCoalescingAssignmentExpression(node.Parent) && node.Parent.AsBinaryExpression().Right == node {
		conditional, looping := c.conditional, c.looping
		c.conditional, c.looping = conditional || !ast.IsForOfStatement(node), looping || loop
		defer func() { c.conditional, c.looping = conditional, looping }()
	}
	switch node.Kind {
	case ast.KindExpressionStatement:
		base := ast.GetLeftmostExpression(unwrap(node.Expression()), false)
		if flow := base.FlowNodeData(); flow != nil && flow.FlowNode != nil && flow.FlowNode.Flags&ast.FlowFlagsUnreachable != 0 {
			return false
		}
	case ast.KindBlock:
		return node.ForEachChild(c.visit) && (ast.IsIfStatement(node.Parent) || ast.IsBlock(node.Parent))
	case ast.KindReturnStatement, ast.KindThrowStatement:
		node.ForEachChild(c.visit)
		return true
	case ast.KindIfStatement:
		stmt := node.AsIfStatement()
		return c.branch(stmt.Expression, stmt.ThenStatement, stmt.ElseStatement)
	case ast.KindConditionalExpression:
		expr := node.AsConditionalExpression()
		return c.branch(expr.Condition, expr.WhenTrue, expr.WhenFalse)
	case ast.KindPrefixUnaryExpression:
		if p := node.AsPrefixUnaryExpression(); p.Operator == ast.KindExclamationToken {
			delete(c.refs, node)
			if v := c.eval(p.Operand); ast.IsBooleanLiteral(v) {
				c.refs[node] = c.boolean(v.Kind == ast.KindFalseKeyword)
			}
			return false
		}
	case ast.KindBinaryExpression:
		b := node.AsBinaryExpression()
		switch b.OperatorToken.Kind {
		case ast.KindEqualsEqualsEqualsToken, ast.KindExclamationEqualsEqualsToken,
			ast.KindLessThanToken, ast.KindLessThanEqualsToken, ast.KindGreaterThanToken, ast.KindGreaterThanEqualsToken:
			c.refs[node] = c.compare(b.OperatorToken.Kind, c.eval(b.Left), c.eval(b.Right))
			return false
		case ast.KindAmpersandAmpersandToken:
			return c.branch(b.Left, b.Right, nil)
		case ast.KindBarBarToken:
			return c.branch(b.Left, nil, b.Right)
		}
		if b.OperatorToken.Kind == ast.KindEqualsToken && (ast.IsIdentifier(unwrap(b.Left)) || ast.IsDestructuringAssignment(node)) {
			return c.visit(b.Right) || c.visit(b.Left)
		}
	case ast.KindArrayLiteralExpression:
		if !utils.Some(node.Elements(), ast.IsSpreadElement) {
			items := make([]*ast.Node, len(node.Elements()))
			for i, e := range node.Elements() {
				items[i] = c.eval(e)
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
	node.ForEachChild(c.visit)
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
		if ast.IsIdentifier(node) && write == nil {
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
		if s := c.localBinding(node); s != nil {
			d := s.ValueDeclaration()
			if c.conditional || c.looping || ast.IsLogicalOrCoalescingAssignmentExpression(write) {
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

// Only a return or throw on both paths makes the next statement unreachable.
func (c *mutationIndex) branch(test, yes, no *ast.Node) bool {
	node := test.Parent
	if v := c.eval(test); !c.looping && ast.IsBooleanLiteral(v) {
		if v.Kind == ast.KindFalseKeyword {
			yes = no
		}
		if ast.IsIfStatement(node) {
			return yes != nil && c.visit(yes)
		}
		if yes != nil {
			v = c.eval(yes)
		}
		c.refs[node] = v
		return false
	}
	delete(c.refs, node)
	conditional := c.conditional
	c.conditional = true
	left := yes != nil && c.visit(yes)
	right := no != nil && c.visit(no)
	c.conditional = conditional || left || right
	return left && right
}

func (c *mutationIndex) boolean(b bool) *ast.Node {
	if b {
		return c.factory.NewKeywordExpression(ast.KindTrueKeyword)
	}
	return c.factory.NewKeywordExpression(ast.KindFalseKeyword)
}

func (c *mutationIndex) compare(op ast.Kind, x, y *ast.Node) *ast.Node {
	if ast.IsEqualityOperator(op) {
		equal := op == ast.KindEqualsEqualsEqualsToken
		switch {
		case ast.IsBooleanLiteral(x) && ast.IsBooleanLiteral(y):
			return c.boolean((x.Kind == y.Kind) == equal)
		case ast.IsStringOrNumericLiteralLike(x) && ast.IsStringOrNumericLiteralLike(y):
			return c.boolean(sameKey(x, y) == equal)
		case ast.IsAssignmentPattern(x) && ast.IsAssignmentPattern(y) &&
			(x != y || x.Parent == nil || ast.IsVariableDeclaration(x.Parent) && ast.IsSourceFile(variableScope(x))):
			return c.boolean((x == y) == equal)
		}
	} else if ast.IsNumericLiteral(x) && ast.IsNumericLiteral(y) {
		l, r := c.keyValue(x).Number, c.keyValue(y).Number
		switch op {
		case ast.KindLessThanToken:
			return c.boolean(l < r)
		case ast.KindLessThanEqualsToken:
			return c.boolean(l <= r)
		case ast.KindGreaterThanToken:
			return c.boolean(l > r)
		case ast.KindGreaterThanEqualsToken:
			return c.boolean(l >= r)
		}
	}
	return nil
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
