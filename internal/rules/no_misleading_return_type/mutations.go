package no_misleading_return_type

import (
	"cmp"
	"slices"

	"github.com/microsoft/TypeScript/tsc/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

type mutation struct {
	receiver, key *ast.Node
	values        []*ast.Node
	method        string
	nested        bool
}

type mutationIndex struct {
	*analysis
	contents      map[*ast.Node][]*ast.Node
	initial       *analysis
	readOnlyBinds utils.Set[*ast.Node]
	assigned      utils.Set[*ast.Node]
}

// Resolve the same aliases twice. First collect insertions and replacements,
// then follow reads through containers whose contents are known at that point.
func (c *analysis) indexMutations() {
	index := mutationIndex{analysis: c, contents: make(map[*ast.Node][]*ast.Node), initial: &analysis{ctx: c.ctx, writes: c.writes}}
	for _, m := range c.targets {
		index.assigned.Add(c.initializer(m.receiver))
		// eslint-utils discards a literal on a direct write, even if the value is unchanged.
		decl := utils.GetVariableDeclaration(c.localBinding(m.receiver), c.ctx.SourceFile)
		if decl != nil && ast.IsAssignmentPattern(unwrap(decl.Initializer())) {
			c.nonStatic.Add(unwrap(decl.Initializer()))
		}
		d := utils.GetDeclaration(c.ctx.TypeChecker, m.receiver.Parent)
		if d != nil && d.Kind == ast.KindSetAccessor && len(d.Parameters()) > 0 && len(m.values) > 0 {
			c.arguments.Add(d.Parameters()[0], m.values[0])
		}
	}
	index.indexCalls()
	stable := &analysis{ctx: c.ctx, writes: c.writes}
	index.trace(index.initial, stable)
	// Calls and assignments are collected separately.
	for writes := range stable.mutations.Values() {
		slices.SortFunc(writes, func(a, b *mutation) int { return cmp.Compare(a.receiver.Pos(), b.receiver.Pos()) })
	}
	index.trace(stable, c)
	c.targets, c.calls, c.elements, c.sources, c.arguments.M = nil, nil, nil, nil, nil
}

func (c *mutationIndex) trace(pass, out *analysis) {
	seen := make(map[*ast.Node]*mutation)
	var write *mutation
	var visit func(bool, ...*ast.Node)
	visit = func(deep bool, nodes ...*ast.Node) {
		for _, node := range nodes {
			if node == nil || deep && pass == c.initial {
				continue
			}
			node = unwrap(node)
			if prev, ok := seen[node]; ok && (prev == nil || !deep && prev == write) {
				continue
			}
			if deep {
				seen[node] = nil
				visit(true, c.contents[node]...)
				for _, m := range pass.mutations.Get(node) {
					visit(true, m.values...)
				}
			} else {
				seen[node] = write
				if source := c.projection(pass, node); source != nil {
					visit(false, source)
					continue
				}
			}
			if pass == c.initial || ast.IsAssignmentPattern(node) {
				out.mutations.Add(node, seen[node])
			}
			c.follow(node, deep, visit)
		}
	}
	for i := range c.targets {
		write = &c.targets[i]
		visit(write.nested, write.receiver)
	}
}

func (c *mutationIndex) follow(node *ast.Node, deep bool, visit func(bool, ...*ast.Node)) {
	if sources, ok := c.sources[node]; ok {
		visit(deep, sources...)
	} else if (ast.IsCallExpression(node) && c.contents[node] == nil) || deep && ast.IsNewExpression(node) {
		visit(true, node.Arguments()...)
		visit(deep, node.Expression())
	}
	switch node.Kind {
	case ast.KindIdentifier:
		tc := c.ctx.TypeChecker
		if node.Text() == "arguments" && tc.IsArgumentsSymbol(tc.GetSymbolAtLocation(node)) {
			visit(true, c.contents[ast.GetThisContainer(node, false, false)]...)
		} else if s := c.localBinding(node); s != nil {
			visit(deep, c.aliasSources(node, s.ValueDeclaration())...)
		}
	case ast.KindBindingElement:
		if deep || ast.GetRestIndicatorOfBindingOrAssignmentElement(node) == nil {
			visit(true, ast.GetRootDeclaration(node))
			visit(deep, node.Initializer())
		}
	case ast.KindParameter:
		if args := c.arguments.Get(node); len(args) > 0 {
			visit(deep, args...)
			return
		}
		fallthrough
	case ast.KindVariableDeclaration, ast.KindPropertyAssignment:
		if ast.IsVariableDeclarationList(node.Parent) && ast.IsForOfStatement(node.Parent.Parent) {
			visit(true, node.Parent.Parent.Expression())
		}
		visit(deep, node.Initializer())
	case ast.KindShorthandPropertyAssignment:
		visit(true, node.Name())
	case ast.KindPropertyAccessExpression, ast.KindElementAccessExpression:
		if d := utils.GetDeclaration(c.ctx.TypeChecker, node); d != nil && ast.GetSourceFileOfNode(d) == c.ctx.SourceFile {
			if d.Kind == ast.KindGetAccessor {
				visit(deep, d.Body())
			} else if ast.IsPropertyDeclaration(d) {
				visit(deep, d.Initializer())
			}
		}
		fallthrough
	case ast.KindForOfStatement, ast.KindSpreadAssignment, ast.KindSpreadElement:
		visit(true, node.Expression())
	case ast.KindConditionalExpression:
		expr := node.AsConditionalExpression()
		visit(deep, expr.WhenTrue, expr.WhenFalse)
	case ast.KindBinaryExpression:
		expr := node.AsBinaryExpression()
		op := expr.OperatorToken.Kind
		if ast.IsLogicalOrCoalescingBinaryOperator(op) || ast.IsLogicalOrCoalescingAssignmentOperator(op) {
			visit(deep, expr.Left, expr.Right)
		} else if op == ast.KindEqualsToken || op == ast.KindCommaToken {
			visit(deep || ast.IsDestructuringAssignment(node), expr.Right)
		}
	case ast.KindArrayLiteralExpression, ast.KindObjectLiteralExpression:
		if deep {
			visit(true, ast.GetElementsOfBindingOrAssignmentPattern(node)...)
		}
	case ast.KindGetAccessor, ast.KindMethodDeclaration:
		if deep {
			visit(true, node.Body())
		}
	case ast.KindBlock:
		ast.ForEachReturnStatement(node, func(stmt *ast.Node) bool { visit(deep, stmt.Expression()); return false })
	case ast.KindThisKeyword:
		fn := ast.GetThisContainer(node, false, false)
		visit(deep, c.sources[fn]...)
		if ast.IsAccessor(fn) && ast.IsObjectLiteralExpression(fn.Parent) && c.accessed(fn) {
			visit(deep, fn.Parent)
		}
	}
}

func (c *mutationIndex) accessed(fn *ast.Node) bool {
	return fn.Kind == ast.KindSetAccessor || !c.unused(fn) || utils.Some(c.elements, func(a *ast.Node) bool {
		k := c.initializer(a.AsElementAccessExpression().ArgumentExpression)
		return c.initializer(a.Expression()) == fn.Parent && (!ast.IsStringOrNumericLiteralLike(k) || k.Text() == ast.GetDeclarationName(fn))
	})
}

func (c *mutationIndex) aliasSources(node, decl *ast.Node) []*ast.Node {
	all := []*ast.Node{decl}
	if writes := c.sources[decl]; len(writes) == 1 && ast.IsAssignmentExpression(writes[0], true) {
		left := writes[0].AsBinaryExpression().Left
		if ast.IsIdentifier(left) {
			switch reachingAssignment(node, decl, left) {
			case decl:
				return []*ast.Node{decl.Initializer()}
			case left:
				return writes
			}
		}
	}

	// Keep the guard and the value from each invocation paired.
	f := node.FlowNodeData().FlowNode
	if f == nil || f.Flags&ast.FlowFlagsCondition == 0 || !ast.IsParameterDeclaration(decl) || decl.Initializer() != nil ||
		len(c.sources[decl]) > 0 {
		return all
	}
	condition, want := unwrap(f.Node), f.Flags&ast.FlowFlagsTrueCondition != 0
	if v := utils.GetVariableDeclaration(c.localBinding(condition), c.ctx.SourceFile); v != nil && ast.IsVarConst(v) {
		condition = unwrap(v.Initializer())
	}
	if ast.IsPrefixUnaryExpression(condition) && condition.AsPrefixUnaryExpression().Operator == ast.KindExclamationToken {
		condition, want = unwrap(condition.AsPrefixUnaryExpression().Operand), !want
	}
	guard := c.localBinding(condition)
	if guard == nil {
		return all
	}
	param := guard.ValueDeclaration()
	args, tests := c.arguments.Get(decl), c.arguments.Get(param)
	if param.Parent != decl.Parent || param.Initializer() != nil || len(args) != len(tests) {
		return all
	}
	_, written := c.writes[guard]
	filtered := utils.FilterIndex(args, func(_ *ast.Node, i int, _ []*ast.Node) bool {
		test := tests[i]
		if written {
			test = c.assignedValue(condition, nil)
		} else if test != nil {
			test = c.currentValue(test)
		}
		return test == nil || !ast.IsBooleanLiteral(test) || (test.Kind == ast.KindTrueKeyword) == want
	})
	if len(filtered) > 0 && utils.IsRestParameterDeclaration(decl) {
		return all
	}
	return filtered
}
