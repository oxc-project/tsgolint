package no_misleading_return_type

import (
	"slices"

	"github.com/microsoft/TypeScript/tsc/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

type mutation struct {
	receiver *ast.Node
	values   []*ast.Node
	nested   bool
}

type mutationIndex struct {
	*analysis
	contents  map[*ast.Node][]*ast.Node
	arguments map[*ast.Node][]*ast.Node
	copies    map[*ast.Node]*ast.Node
}

// Resolve calls and writes before discarding any initializers. A write can
// reach several objects even when its target has no single static value.
func (c *analysis) indexMutations() {
	initial := &analysis{ctx: c.ctx, writes: c.writes}
	index := mutationIndex{
		analysis:  c,
		contents:  make(map[*ast.Node][]*ast.Node),
		arguments: make(map[*ast.Node][]*ast.Node),
		copies:    make(map[*ast.Node]*ast.Node),
	}
	for _, call := range c.calls {
		index.indexCall(initial, call)
	}
	stable := &analysis{ctx: c.ctx, writes: c.writes}
	for _, target := range c.targets {
		value := initial.keyValue(target.receiver)
		// Array methods can move elements without storing a new value.
		if value.kind != arrayValue && len(target.values) == 0 {
			continue
		}
		var origin *ast.Node
		if value.literal != nil {
			origin = value.literal.node
			stable.mutations.Add(origin)
		} else if symbol := c.localBinding(target.receiver); symbol != nil {
			origin = symbol.ValueDeclaration()
		}
		if origin != nil {
			index.contents[origin] = append(index.contents[origin], target.values...)
		}
	}
	index.traceMutations(stable)
	c.targets, c.calls, c.sources = nil, nil, nil
}

func (c *mutationIndex) indexCall(initial *analysis, call *ast.Node) {
	args := call.Arguments()
	callee := ast.SkipOuterExpressions(call.Expression(), ast.OEKAll)
	var receiver *ast.Node
	if ast.IsAccessExpression(callee) {
		receiver = callee.Expression()
		name, _ := initial.memberName(callee)
		switch name {
		case "copyWithin", "fill", "pop", "push", "reverse", "shift", "sort", "splice", "unshift", "":
			c.targets = append(c.targets, mutation{receiver: receiver, values: args})
		}
	}
	if receiver == nil && ast.IsExpressionStatement(call.Parent) &&
		utils.Every(args, func(arg *ast.Node) bool { return ast.IsPrimitiveLiteralValue(arg, true) }) {
		return
	}

	sig := c.ctx.TypeChecker.GetResolvedSignature(call)
	if sig == nil || sig.Declaration() == nil {
		return
	}
	decl := sig.Declaration()
	if utils.IsSourceFileDefaultLibrary(c.ctx.Program, ast.GetSourceFileOfNode(decl)) {
		c.indexBuiltin(call, callee, decl)
		return
	}
	if !ast.IsFunctionLikeDeclaration(decl) {
		decl = c.functionDeclaration(callee)
	}
	source := c.bindCall(decl, receiver, args)
	if source != nil && ast.IsCallExpression(call) && !ast.IsExpressionStatement(call.Parent) {
		c.sources[call] = []*ast.Node{source}
	}
}

func (c *mutationIndex) bindCall(decl, receiver *ast.Node, args []*ast.Node) *ast.Node {
	if !ast.IsFunctionLikeDeclaration(decl) || ast.GetSourceFileOfNode(decl) != c.ctx.SourceFile {
		return nil
	}
	// The implementation of an overload binds its own parameters.
	if decl.Body() == nil {
		sym := c.ctx.TypeChecker.GetSymbolOfDeclaration(decl)
		if sym == nil {
			return nil
		}
		for _, candidate := range sym.Declarations() {
			if candidate.Kind == decl.Kind && candidate.Body() != nil {
				decl = candidate
				break
			}
		}
	}
	if decl.Body() == nil {
		return nil
	}
	if receiver != nil && !ast.IsArrowFunction(decl) {
		c.sources[decl] = append(c.sources[decl], receiver)
	}
	source := decl.Body()
	var returned *ast.Node
	if expr := singleReturn(source); expr != nil {
		source = expr
		symbol := c.localBinding(expr)
		if _, written := c.writes[symbol]; !written && symbol != nil {
			returned = symbol.ValueDeclaration()
		}
	}
	for _, param := range decl.Parameters() {
		if len(args) == 0 {
			break
		}
		if ast.IsThisParameter(param) {
			continue
		}
		if utils.IsRestParameterDeclaration(param) {
			c.contents[param] = append(c.contents[param], args...)
			break
		}
		c.arguments[param] = append(c.arguments[param], args[0])
		if args[0] == nil || !ast.IsSpreadElement(args[0]) {
			// Returning a parameter aliases only the argument of this call.
			if param == returned && param.Initializer() == nil {
				source = args[0]
			}
			args = args[1:]
		} else if len(args) > 1 {
			// Any later parameter can receive the spread or a following argument.
			c.sources[args[0]] = args[1:]
			args = args[:1]
		}
	}
	return source
}

func singleReturn(body *ast.Node) *ast.Node {
	if ast.IsBlock(body) {
		stmts := body.Statements()
		if len(stmts) != 1 || !ast.IsReturnStatement(stmts[0]) || stmts[0].Expression() == nil {
			return nil
		}
		body = stmts[0].Expression()
	}
	return ast.SkipOuterExpressions(body, ast.OEKAll)
}

// A type annotation can supply the call signature instead of the function body.
func (c *analysis) functionDeclaration(expr *ast.Node) *ast.Node {
	expr = ast.SkipOuterExpressions(expr, ast.OEKAll)
	symbol := c.localBinding(expr)
	if _, written := c.writes[symbol]; !written {
		if decl := utils.GetVariableDeclaration(symbol, c.ctx.SourceFile); decl != nil {
			expr = ast.SkipOuterExpressions(decl.Initializer(), ast.OEKAll)
		}
	}
	if ast.IsFunctionExpressionOrArrowFunction(expr) {
		return expr
	}
	return utils.GetDeclaration(c.ctx.TypeChecker, expr)
}

func (c *mutationIndex) indexBuiltin(call, callee, decl *ast.Node) {
	args := call.Arguments()
	name := ast.GetDeclarationName(decl)
	var owner string
	if ast.IsInterfaceDeclaration(decl.Parent) {
		owner = decl.Parent.Name().Text()
	} else if ast.IsModuleBlock(decl.Parent) {
		owner = decl.Parent.Parent.Name().Text()
	}
	if (owner == "Array" || owner == "ReadonlyArray") && ast.IsAccessExpression(callee) {
		c.indexArrayCall(call, callee, name)
		return
	}
	if len(args) == 0 {
		return
	}
	switch name {
	case "call", "apply":
		if owner == "Reflect" && name == "apply" {
			args = args[1:]
		} else if owner != "CallableFunction" || !ast.IsAccessExpression(callee) || c.isReadOnlyCall(callee.Expression()) {
			return
		}
		for i, arg := range args {
			c.targets = append(c.targets, mutation{receiver: arg, nested: name == "apply" && i == 1})
		}
	case "assign", "defineProperty", "defineProperties", "set", "deleteProperty":
		if owner == "ObjectConstructor" {
			c.sources[call] = args[:1]
		} else if owner != "Reflect" {
			return
		}
		c.targets = append(c.targets, mutation{receiver: args[0], values: args[1:]})
	}
}

// A call signature alone cannot exclude writes through this or arguments.
func (c *analysis) isReadOnlyCall(fn *ast.Node) bool {
	decl := c.functionDeclaration(fn)
	if decl == nil {
		return false
	}
	if decl.Kind == ast.KindMethodSignature && ast.IsInterfaceDeclaration(decl.Parent) {
		return decl.Parent.Name().Text() == "Object" && utils.IsSourceFileDefaultLibrary(c.ctx.Program, ast.GetSourceFileOfNode(decl))
	}
	if (!ast.IsFunctionDeclaration(decl) && !ast.IsFunctionExpressionOrArrowFunction(decl)) || decl.Body() == nil {
		return false
	}
	for _, param := range decl.Parameters() {
		if param.Initializer() != nil || !ast.IsIdentifier(param.Name()) {
			return false
		}
	}
	body := decl.Body()
	if ast.IsBlock(body) && len(body.Statements()) == 0 {
		return true
	}
	expr := singleReturn(body)
	for expr != nil && ast.IsPropertyAccessExpression(expr) {
		expr = expr.Expression()
	}
	return expr != nil && ast.IsIdentifier(expr)
}

func (c *mutationIndex) indexArrayCall(call, callee *ast.Node, name string) {
	// A member access traces into the array, including later insertions.
	array, args := callee.Expression(), call.Arguments()
	switch name {
	case "pop", "shift":
		if ast.IsArrayLiteralExpression(array) && len(array.Elements()) != 0 {
			i := 0
			if name == "pop" {
				i = len(array.Elements()) - 1
			}
			if !ast.IsSpreadElement(array.Elements()[i]) {
				c.sources[call] = array.Elements()[i : i+1]
				return
			}
		}
		c.sources[call] = []*ast.Node{callee}
	case "at":
		// Parameters have no literal for projectedLiteral to index.
		if symbol := c.localBinding(array); symbol != nil && ast.IsParameterDeclaration(symbol.ValueDeclaration()) {
			c.sources[call] = []*ast.Node{callee}
		}
	case "slice":
		if len(args) == 0 {
			c.copies[call] = array
		}
	case "splice", "copyWithin", "fill", "reverse", "sort", "values", "entries":
		c.contents[call] = []*ast.Node{array}
	case "concat":
		c.contents[call] = append([]*ast.Node{array}, args...)
	case "reduce", "reduceRight":
		c.sources[call] = append([]*ast.Node{callee}, args...)
	}
	if len(args) == 0 {
		return
	}
	switch name {
	case "sort", "reduce", "reduceRight":
		c.bindCall(c.functionDeclaration(args[0]), nil, []*ast.Node{callee, callee})
	case "forEach", "map", "filter", "some", "every", "find", "findIndex", "findLast", "findLastIndex":
		var thisArg *ast.Node
		if len(args) > 1 {
			thisArg = args[1]
		}
		source := c.bindCall(c.functionDeclaration(args[0]), thisArg, []*ast.Node{callee, nil, array})
		if name == "map" && source != nil {
			if source == callee {
				c.copies[call] = array
			} else if ast.IsIdentifier(source) || ast.IsAccessExpression(source) {
				c.contents[call] = []*ast.Node{source}
			}
		}
	}
}

// Only nested writes can affect the objects held by a container.
func (c *mutationIndex) traceMutations(stable *analysis) {
	seen := make(map[*ast.Node]bool)
	add := func(nested bool, nodes ...*ast.Node) {
		for _, node := range nodes {
			if node != nil {
				c.targets = append(c.targets, mutation{receiver: node, nested: nested})
			}
		}
	}
	for len(c.targets) > 0 {
		last := len(c.targets) - 1
		target := c.targets[last]
		c.targets = c.targets[:last]
		node, nested := ast.SkipOuterExpressions(target.receiver, ast.OEKAll), target.nested
		if deep, ok := seen[node]; ok && (deep || !nested) {
			continue
		}
		seen[node] = nested
		if nested {
			add(true, c.contents[node]...)
		}
		if !nested && ast.IsBindingElement(node) && ast.GetRestIndicatorOfBindingOrAssignmentElement(node) != nil {
			continue
		}
		if lit := c.projectedLiteral(stable, node, nested); lit != nil {
			c.mutations.Add(lit.node)
			continue
		}
		if array := c.copies[node]; array != nil {
			if nested {
				add(true, array)
			}
			continue
		}
		if sources := c.sources[node]; len(sources) > 0 {
			add(nested, sources...)
		} else if (ast.IsCallExpression(node) || ast.IsNewExpression(node)) && len(c.contents[node]) == 0 {
			// An unknown result can point into an argument, e.g. Reflect.get(box, key).
			add(true, node.Arguments()...)
		}
		switch node.Kind {
		case ast.KindIdentifier:
			if symbol := c.localBinding(node); symbol != nil {
				add(nested, c.aliasSource(symbol.ValueDeclaration(), node))
			}
		case ast.KindBindingElement:
			add(true, ast.GetRootDeclaration(node))
			add(nested, node.Initializer())
		case ast.KindParameter:
			add(nested, c.arguments[node]...)
			add(nested, node.Initializer())
		case ast.KindVariableDeclaration, ast.KindPropertyAssignment:
			if ast.IsVariableDeclarationList(node.Parent) && ast.IsForOfStatement(node.Parent.Parent) {
				add(true, node.Parent.Parent.Expression())
			}
			add(nested, node.Initializer())
		case ast.KindShorthandPropertyAssignment:
			add(true, node.Name())
		case ast.KindPropertyAccessExpression, ast.KindElementAccessExpression:
			decl := utils.GetDeclaration(c.ctx.TypeChecker, node)
			if decl != nil && ast.GetSourceFileOfNode(decl) == c.ctx.SourceFile {
				switch decl.Kind {
				case ast.KindGetAccessor:
					add(nested, decl.Body())
				case ast.KindPropertyDeclaration:
					add(nested, decl.Initializer())
				}
			}
			add(true, node.Expression())
		case ast.KindForOfStatement, ast.KindSpreadAssignment, ast.KindSpreadElement:
			add(true, node.Expression())
		case ast.KindConditionalExpression:
			expr := node.AsConditionalExpression()
			add(nested, expr.WhenTrue, expr.WhenFalse)
		case ast.KindBinaryExpression:
			expr := node.AsBinaryExpression()
			op := expr.OperatorToken.Kind
			if ast.IsLogicalOrCoalescingBinaryOperator(op) || ast.IsLogicalOrCoalescingAssignmentOperator(op) {
				add(nested, expr.Left, expr.Right)
			} else if op == ast.KindEqualsToken || op == ast.KindCommaToken {
				add(nested || ast.IsDestructuringAssignment(node), expr.Right)
			}
		case ast.KindArrayLiteralExpression, ast.KindObjectLiteralExpression:
			c.mutations.Add(node)
			if nested {
				add(true, ast.GetElementsOfBindingOrAssignmentPattern(node)...)
			}
		case ast.KindBlock:
			ast.ForEachReturnStatement(node, func(stmt *ast.Node) bool {
				add(nested, stmt.Expression())
				return false
			})
		case ast.KindThisKeyword:
			method := ast.GetThisContainer(node, false, false)
			add(nested, c.sources[method]...)
			if method != nil && ast.IsMethodDeclaration(method) && ast.IsObjectLiteralExpression(method.Parent) {
				add(nested, method.Parent)
			}
		}
	}
}

// A known property or branch narrows the write to just one object.
func (c *mutationIndex) projectedLiteral(stable *analysis, node *ast.Node, nested bool) *keyLiteral {
	if nested {
		return nil
	}
	if ast.IsAccessExpression(node) {
		if name := ast.GetElementOrPropertyAccessName(node); name != nil {
			array := node.Expression()
			if original := c.copies[array]; original != nil {
				array = original
			}
			return stable.keyValue(array).property(name.Text()).literal
		}
	}
	if ast.IsCallExpression(node) || ast.IsConditionalExpression(node) {
		return stable.keyValue(node).literal
	}
	if ast.IsBindingElement(node) {
		if init := ast.GetRootDeclaration(node).Initializer(); init != nil {
			return bindingValue(stable.keyValue(init), node).literal
		}
	}
	return nil
}

// A single unconditional assignment splits a local alias into two lifetimes.
func (c *analysis) aliasSource(decl, use *ast.Node) *ast.Node {
	writes := c.sources[decl]
	if len(writes) != 1 || (!ast.IsVariableDeclaration(decl) && !ast.IsParameterDeclaration(decl)) {
		return decl
	}
	write := writes[0]
	if !ast.IsAssignmentExpression(write, true) || !ast.IsIdentifier(write.AsBinaryExpression().Left) ||
		!ast.IsExpressionStatement(write.Parent) {
		return decl
	}
	block := write.Parent.Parent
	stmt := ast.FindAncestor(use, ast.IsStatement)
	if stmt == nil || stmt.Parent != block || !block.CanHaveStatements() || variableScope(write) != variableScope(use) {
		return decl
	}
	if write.End() <= use.Pos() {
		return write
	}
	if init := ast.FindAncestor(decl, ast.IsVariableStatement); init != nil && init.Parent == block && use.End() <= write.Pos() {
		return decl.Initializer()
	}
	return decl
}

func bindingValue(source keyValue, binding *ast.Node) keyValue {
	if parent := binding.Parent.Parent; ast.IsBindingElement(parent) {
		source = bindingValue(source, parent)
	}
	if source.kind == arrayValue && ast.IsArrayBindingPattern(binding.Parent) {
		return source.literal.at(slices.Index(binding.Parent.Elements(), binding))
	}
	if text, ok := ast.TryGetTextOfPropertyName(binding.PropertyNameOrName()); ok {
		return source.property(text)
	}
	return keyValue{}
}
