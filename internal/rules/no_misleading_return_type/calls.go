package no_misleading_return_type

import (
	"cmp"
	"slices"

	"github.com/microsoft/TypeScript/tsc/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

func functionExpression(fn *ast.Node, returnOnly bool) *ast.Node {
	if !ast.IsFunctionLikeDeclaration(fn) || fn.Body() == nil {
		return nil
	}
	body := fn.Body()
	if !ast.IsBlock(body) {
		return unwrap(body)
	}
	stmts := body.Statements()
	if len(stmts) == 0 || len(stmts) > 1 && (!returnOnly || !utils.Every(stmts[:len(stmts)-1], ast.IsVariableStatement)) {
		return nil
	}
	last := stmts[len(stmts)-1]
	if (ast.IsReturnStatement(last) || !returnOnly && ast.IsExpressionStatement(last)) && last.Expression() != nil {
		return unwrap(last.Expression())
	}
	return nil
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
	expr := functionExpression(decl, false)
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
	local := ast.IsFunctionLikeDeclaration(fn) && ast.GetSourceFileOfNode(fn) == c.ctx.SourceFile && c.active.AddIfAbsent(fn)
	if !local || c.conditional {
		c.escape(append([]*ast.Node{receiver}, args...)...)
	}
	if !local {
		if fn != nil && ast.IsVariableDeclaration(fn) {
			c.escape(fn)
		}
		return nil
	}
	defer c.active.Delete(fn)
	conditional := c.conditional
	defer func() { c.conditional = conditional }()
	// A returned closure or literal can retain the previous invocation's arguments.
	if v := c.results[fn]; ast.IsNodeDescendantOf(v, fn) && (ast.IsAssignmentPattern(v) || ast.IsFunctionLikeDeclaration(v) || ast.IsCallExpression(v)) {
		c.escape(c.refs[fn])
		c.escape(fn.Parameters()...)
	}
	c.refs[fn] = receiver
	if !ast.IsArrowFunction(fn) {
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
		c.bind(p, elementAt(args, 0))
		args = args[min(1, len(args)):]
	}
	c.visit(fn.Body())
	v := c.value(functionExpression(fn, true))
	// Repeated calls share the syntax node but allocate distinct objects.
	if fields := c.fields(v, fn); fields != nil {
		instance := c.factory.NewObjectLiteralExpression(nil, false)
		for _, m := range fields {
			if ref := m.values[0]; ast.IsNodeDescendantOf(ref, fn) && !ast.IsPrimitiveLiteralValue(ref, false) {
				c.results[fn] = v
				return v
			}
			c.mutations.Add(instance, &m)
		}
		v = instance
	}
	c.results[fn] = v
	return v
}

func (c *mutationIndex) call(node *ast.Node) *ast.Node {
	tc := c.ctx.TypeChecker
	expr := unwrap(node.Expression())
	fn := c.eval(node.Expression())
	var obj, decl *ast.Node
	if ast.IsAccessExpression(expr) {
		obj = c.value(expr.Expression())
	}
	var args []*ast.Node
	for _, arg := range node.Arguments() {
		c.visit(arg)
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
	if len(args) == 1 && ast.IsCallExpression(node) && c.isGlobal(expr, "Boolean") && ast.IsBooleanLiteral(args[0]) {
		return args[0]
	}
	if sig := tc.GetResolvedSignature(node); sig != nil {
		decl = sig.Declaration()
	}
	if decl == nil || decl.Kind == ast.KindFunctionType || !utils.IsSourceFileDefaultLibrary(c.ctx.Program, ast.GetSourceFileOfNode(decl)) {
		if decl != nil && ast.IsFunctionDeclaration(decl) && ast.HasAmbientModifier(decl) && ast.GetDeclarationName(decl) == "structuredClone" && fn == decl {
			c.items[node] = []*ast.Node{}
			return node
		}
		if fn == expr && obj != nil && !c.mutations.Has(obj) {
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
		receiver, args := args[0], args[1:]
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
			if name == "defineProperties" {
				c.redefined.Add(target)
			} else if ast.IsObjectLiteralExpression(target) && utils.Some(target.Properties(), ast.IsSetAccessorDeclaration) {
				c.escape(target)
			}
			for _, arg := range args[1:] {
				fields := c.fields(arg, nil)
				if fields == nil {
					c.write(mutation{receiver: target, values: []*ast.Node{arg}})
				}
				for _, m := range fields {
					m.receiver = target
					c.write(m)
				}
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
			if name == "defineProperty" && len(m.values) == 1 {
				desc := m.values[0]
				m.values = []*ast.Node{cmp.Or(c.property(desc, "value"), desc)}
				// A value-only update to an own property preserves enumerability.
				if m.values[0] == desc || !ast.IsObjectLiteralExpression(desc) || len(desc.Properties()) != 1 ||
					c.literalMember(target, m.key.Text()) == nil {
					c.redefined.Add(target)
				}
			}
			c.write(m)
			return target
		}
	case "Array", "ReadonlyArray", "Map", "ReadonlyMap", "WeakMap", "Set", "ReadonlySet", "WeakSet":
		if obj != nil {
			if key := c.accessKey(expr); key != nil {
				return c.collection(node, obj, key.Text(), args)
			}
			c.escape(obj)
		}
	}
	return nil
}

func (c *mutationIndex) collection(call, obj *ast.Node, name string, args []*ast.Node) *ast.Node {
	list := c.items[obj]
	m := mutation{receiver: obj, method: name, values: args, call: call}
	switch name {
	case "set", "add", "copyWithin", "fill", "reverse":
		c.write(m)
		return obj
	case "push", "sort", "splice", "unshift":
		c.write(m)
	case "pop", "shift":
		c.write(m)
		if list == nil && ast.IsArrayLiteralExpression(obj) && len(c.mutations.Get(obj)) == 1 {
			list = obj.Elements()
		}
		if name == "pop" {
			return elementAt(list, len(list)-1)
		}
		return elementAt(list, 0)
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
	if selected := c.selectedElements(list, name, call.Arguments()); selected != nil {
		if name == "find" && len(selected) > 0 {
			return selected[0]
		}
		c.items[call] = selected
		return call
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
	case "forEach", "map", "filter", "some", "every", "find", "findIndex", "findLast", "findLastIndex":
		receiver := elementAt(args, 1)
		if list == nil && !c.isReadOnlyCall(args[0]) {
			c.escape(obj)
		}
		for i := range list {
			item := elementAt(c.items[obj], i)
			if item == nil || c.redefined.Has(obj) {
				c.escape(obj)
				return nil
			}
			value := c.invoke(args[0], receiver, []*ast.Node{c.value(item), nil, obj})
			if name == "map" && value != nil {
				c.items[call] = append(c.items[call], value)
			}
		}
	}
	return nil
}
