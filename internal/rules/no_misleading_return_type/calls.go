package no_misleading_return_type

import (
	"slices"

	"github.com/microsoft/TypeScript/tsc/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

func singleExpression(fn *ast.Node) *ast.Node {
	if !ast.IsFunctionLikeDeclaration(fn) || fn.Body() == nil {
		return nil
	}
	body := fn.Body()
	if ast.IsBlock(body) {
		stmts := body.Statements()
		if len(stmts) != 1 || (!ast.IsReturnStatement(stmts[0]) && !ast.IsExpressionStatement(stmts[0])) ||
			stmts[0].Expression() == nil {
			return nil
		}
		body = stmts[0].Expression()
	}
	return unwrap(body)
}

func simpleParameters(fn *ast.Node) bool {
	return utils.Every(fn.Parameters(), func(p *ast.Node) bool { return ast.IsIdentifier(p.Name()) && p.Initializer() == nil })
}

func (c *analysis) isBuiltinMethod(decl *ast.Node, owner string) bool {
	return decl != nil && decl.Kind == ast.KindMethodSignature && ast.IsInterfaceDeclaration(decl.Parent) &&
		decl.Parent.Name().Text() == owner && utils.IsSourceFileDefaultLibrary(c.ctx.Program, ast.GetSourceFileOfNode(decl))
}

// A call signature alone cannot exclude writes through this or arguments.
func (c *analysis) isReadOnlyCall(decl *ast.Node) bool {
	if !ast.IsFunctionLikeDeclaration(decl) || decl.Body() == nil {
		return c.isBuiltinMethod(decl, "Object")
	}
	body := decl.Body()
	expr := singleExpression(decl)
	return simpleParameters(decl) && (ast.IsBlock(body) && len(body.Statements()) == 0 || expr != nil && ast.IsDottedName(expr))
}

func (c *mutationIndex) invoke(fn, receiver *ast.Node, args []*ast.Node) *ast.Node {
	if !c.spend(1 + len(args)) {
		return nil
	}
	// The first bind fixes this. Later bindings only add arguments.
	for bound, ok := c.bound[fn]; ok; bound, ok = c.bound[fn] {
		if len(bound) == 0 || !c.spend(len(bound)+len(args)) {
			return nil
		}
		fn, receiver, args = bound[0], bound[1], slices.Concat(bound[2:], args)
	}
	if ast.IsFunctionLikeDeclaration(fn) && fn.Body() == nil {
		fn = c.overload(fn)
	}
	if !ast.IsFunctionLikeDeclaration(fn) || ast.GetSourceFileOfNode(fn) != c.ctx.SourceFile || !c.active.AddIfAbsent(fn) {
		c.escape(append([]*ast.Node{receiver}, args...)...)
		if fn != nil && ast.IsVariableDeclaration(fn) {
			c.escape(fn)
		}
		return nil
	}
	conditional := c.conditional
	defer func() { c.conditional = conditional }()
	if conditional {
		c.escape(append([]*ast.Node{receiver}, args...)...)
	}
	defer c.active.Delete(fn)
	result := fn.Body()
	if ast.IsBlock(result) {
		stmts := result.Statements()
		if len(stmts) == 0 || !ast.IsReturnStatement(stmts[len(stmts)-1]) || !utils.Every(stmts[:len(stmts)-1], ast.IsVariableStatement) {
			result = nil
		} else {
			result = stmts[len(stmts)-1].Expression()
		}
	}
	// A returned closure or literal can retain the previous invocation's arguments.
	if result != nil && c.called.Has(fn) && (ast.IsAssignmentPattern(result) || ast.IsFunctionLikeDeclaration(result) || ast.IsCallExpression(result)) {
		for _, p := range fn.Parameters() {
			c.escape(c.refs[p])
		}
	}
	c.refs[fn] = receiver
	if ast.IsBlock(fn.Body()) && !ast.IsArrowFunction(fn) {
		c.items[fn.Body()] = append([]*ast.Node{}, args...)
	}
	for _, p := range fn.Parameters() {
		if ast.IsThisParameter(p) {
			continue
		}
		if utils.IsRestParameterDeclaration(p) {
			c.refs[p] = p
			c.items[p] = append([]*ast.Node{}, args...)
			break
		}
		var arg *ast.Node
		if len(args) > 0 {
			arg, args = args[0], args[1:]
		}
		if arg == nil || c.isGlobal(arg, "undefined") {
			arg = p.Initializer()
		}
		c.bind(p, arg)
	}
	c.scan(fn)
	return c.value(result)
}

func (c *mutationIndex) call(node *ast.Node) *ast.Node {
	tc := c.ctx.TypeChecker
	expr := unwrap(node.Expression())
	var obj, decl *ast.Node
	if ast.IsAccessExpression(expr) {
		obj = c.value(expr.Expression())
	}
	if sig := tc.GetResolvedSignature(node); sig != nil {
		decl = sig.Declaration()
	}
	var args []*ast.Node
	for _, arg := range node.Arguments() {
		if ast.IsSpreadElement(arg) {
			arr := c.value(arg.Expression())
			if items := c.items[arr]; items != nil && !c.redefined.Has(arr) && c.spend(len(items)) && !slices.Contains(items, nil) {
				args = append(args, items...)
				continue
			}
			c.escape(arg)
		}
		args = append(args, c.value(arg))
	}
	fn := c.value(expr)
	if decl == nil || decl.Kind == ast.KindFunctionType || !utils.IsSourceFileDefaultLibrary(c.ctx.Program, ast.GetSourceFileOfNode(decl)) {
		if decl != nil && ast.IsFunctionDeclaration(decl) && ast.HasAmbientModifier(decl) && ast.GetDeclarationName(decl) == "structuredClone" && fn == decl {
			c.items[node] = []*ast.Node{}
			return node
		}
		if fn == expr && ast.IsAccessExpression(expr) && obj != nil && len(c.mutations.Get(obj)) == 0 {
			fn = decl
		}
		return c.invoke(fn, obj, args)
	}
	name := ast.GetDeclarationName(decl)
	owner := decl.Parent
	if ast.IsModuleBlock(owner) {
		owner = owner.Parent
	}
	builtin := ast.GetDeclarationName(owner)
	if builtin == "Reflect" && name == "apply" && len(args) > 0 {
		builtin, obj, args = "CallableFunction", args[0], args[1:]
	}
	if builtin == "CallableFunction" && len(args) > 0 {
		method := utils.GetDeclaration(tc, obj)
		if c.isBuiltinMethod(method, "Object") ||
			name == "bind" && c.isBuiltinMethod(method, "CallableFunction") && c.isReadOnlyCall(args[0]) {
			c.bound[node] = nil
			return node
		}
		if name == "bind" {
			c.bound[node] = append([]*ast.Node{obj}, args...)
			return node
		}
		receiver := args[0]
		args = args[1:]
		if name == "apply" && len(args) > 0 {
			list := c.items[args[0]]
			if list == nil || c.redefined.Has(args[0]) {
				c.escape(receiver, args[0])
				return nil
			}
			args = list
		}
		return c.invoke(obj, receiver, args)
	}

	switch builtin {
	case "MapConstructor":
		if ast.IsNewExpression(node) && len(args) == 1 {
			for _, pair := range c.items[args[0]] {
				c.write(mutation{receiver: node, method: "set", values: c.items[pair]})
			}
		}
	case "Reflect", "ObjectConstructor":
		if len(args) == 0 {
			return nil
		}
		target := args[0]
		switch name {
		case "freeze", "seal", "preventExtensions":
			return target
		case "create":
			c.items[node] = []*ast.Node{}
		case "assign", "defineProperties":
			for _, arg := range args[1:] {
				c.write(mutation{receiver: target, method: name, values: []*ast.Node{arg}})
			}
			return target
		case "set", "defineProperty", "deleteProperty":
			if name == "set" && len(args) > 3 {
				target = args[3]
			}
			m := mutation{receiver: target}
			if len(args) > 1 && ast.IsStringOrNumericLiteralLike(args[1]) {
				m.key, m.values = args[1], args[2:]
			}
			if name == "defineProperty" {
				c.redefined.Add(target)
				if len(m.values) == 1 {
					if v := c.property(m.values[0], "value"); v != nil {
						m.values = []*ast.Node{v}
					}
				}
			}
			c.write(m)
			return target
		}
	case "Array", "ReadonlyArray", "Map", "ReadonlyMap", "WeakMap", "Set", "ReadonlySet", "WeakSet":
		if obj != nil {
			if ast.IsElementAccessExpression(expr) {
				resolved := c.value(expr.AsElementAccessExpression().ArgumentExpression)
				if ast.IsStringOrNumericLiteralLike(resolved) {
					name = resolved.Text()
				} else {
					c.escape(obj)
				}
			}
			return c.collection(node, obj, name, args)
		}
	}
	return nil
}

func (c *mutationIndex) collection(call, obj *ast.Node, name string, args []*ast.Node) *ast.Node {
	list := c.items[obj]
	switch name {
	case "set", "add", "copyWithin", "fill", "pop", "push", "reverse", "shift", "sort", "splice", "unshift":
		c.write(mutation{receiver: obj, method: name, values: args, call: call})
		if name == "set" || name == "add" || name == "reverse" || name == "fill" || name == "copyWithin" {
			return obj
		}
	}
	if name == "get" && len(args) > 0 && ast.IsStringOrNumericLiteralLike(args[0]) {
		for _, m := range slices.Backward(c.mutations.Get(obj)) {
			if m == nil || m.method != "set" || len(m.values) != 2 || m.values[0] == nil || !ast.IsStringOrNumericLiteralLike(m.values[0]) {
				return nil
			}
			if sameKey(args[0], m.values[0]) {
				return m.values[1]
			}
		}
	}
	if name == "at" && len(args) == 1 && ast.IsNumericLiteral(args[0]) {
		return elementAt(list, arrayIndex(args[0].Text()))
	}
	if (name == "pop" || name == "shift") && ast.IsArrayLiteralExpression(obj) && list == nil {
		list = obj.Elements()
	}
	if selected := c.selectedElements(list, name, call.Arguments()); selected != nil {
		if len(selected) == 0 || name == "filter" || name == "slice" {
			c.items[call] = selected
			return call
		}
		return elementAt(selected, 0)
	}
	if name == "filter" || name == "concat" {
		c.items[call] = nil
	}
	if len(args) == 0 || c.isGlobal(args[0], "Boolean") {
		return nil
	}
	switch name {
	case "sort", "reduce", "reduceRight":
		if !c.isReadOnlyCall(args[0]) {
			c.invoke(args[0], nil, []*ast.Node{call, call})
		}
		return nil
	case "forEach", "map", "filter", "some", "every", "find", "findIndex", "findLast", "findLastIndex":
		receiver := elementAt(args, 1)
		if list == nil {
			if !c.isReadOnlyCall(args[0]) {
				c.escape(obj)
			}
			return nil
		}
		for _, item := range list {
			value := c.invoke(args[0], receiver, []*ast.Node{c.value(item), nil, obj})
			if name == "map" && value != nil {
				c.items[call] = append(c.items[call], value)
			}
		}
	}
	return nil
}
