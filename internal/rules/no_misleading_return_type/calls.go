package no_misleading_return_type

import (
	"github.com/microsoft/TypeScript/tsc/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

// Resolve direct calls first so callbacks can refer to their parameters.
func (c *mutationIndex) indexCalls() {
	type site struct{ call, callee, receiver, decl *ast.Node }
	var builtins, pending []site
	tc := c.ctx.TypeChecker
	for _, call := range c.calls {
		callee := unwrap(call.Expression())
		var receiver, fn *ast.Node
		if ast.IsAccessExpression(callee) {
			receiver = callee.Expression()
		}
		if sig := tc.GetResolvedSignature(call); sig != nil {
			fn = sig.Declaration()
		}
		switch {
		case fn != nil && ast.IsFunctionDeclaration(fn) && ast.HasAmbientModifier(fn) &&
			ast.IsSourceFile(fn.Parent) && ast.GetDeclarationName(fn) == "structuredClone" &&
			utils.GetDeclaration(tc, c.initializer(callee)) == fn && c.overload(fn) == nil:
			c.sources[call] = nil
		case fn != nil && fn.Kind != ast.KindFunctionType && utils.IsSourceFileDefaultLibrary(c.ctx.Program, ast.GetSourceFileOfNode(fn)):
			builtins = append(builtins, site{call, callee, receiver, fn})
		case ast.IsFunctionLikeDeclaration(fn):
			c.bind(call, fn, receiver, call.Arguments())
		default:
			pending = append(pending, site{call, callee, receiver, nil})
		}
	}
	for _, s := range builtins {
		c.builtin(s.call, s.callee, s.receiver, s.decl)
	}
	for _, s := range pending {
		if !c.readOnlyBinds.Has(c.initializer(s.callee)) {
			c.bind(s.call, c.functionDeclaration(s.callee), s.receiver, s.call.Arguments())
		}
	}
}

func (c *mutationIndex) bind(call, fn, receiver *ast.Node, args []*ast.Node) *ast.Node {
	if ast.IsFunctionLikeDeclaration(fn) && fn.Body() == nil {
		fn = c.overload(fn)
	}
	if len(args) == 1 && ast.IsSpreadElement(args[0]) {
		if list := unwrap(args[0].Expression()); ast.IsArrayLiteralExpression(list) {
			args = list.Elements()
		}
	}
	if !ast.IsFunctionLikeDeclaration(fn) || ast.IsAccessor(fn) || ast.GetSourceFileOfNode(fn) != c.ctx.SourceFile ||
		receiver != nil && ast.IsSpreadElement(receiver) || utils.Some(args, ast.IsSpreadElement) {
		for _, arg := range append([]*ast.Node{receiver}, args...) {
			c.targets = append(c.targets, mutation{receiver: arg, nested: true})
		}
		return nil
	}
	if receiver != nil && !ast.IsArrowFunction(fn) {
		c.sources[fn] = append(c.sources[fn], receiver)
	}
	c.contents[fn] = append(c.contents[fn], args...)
	result := fn.Body()
	if expr := singleExpression(result); expr != nil && (!ast.IsBlock(result) || ast.IsReturnStatement(result.Statements()[0])) {
		result = expr
	}
	returned := c.localBinding(result)
	for _, p := range fn.Parameters() {
		if ast.IsThisParameter(p) {
			continue
		}
		if utils.IsRestParameterDeclaration(p) {
			// Rest creates a fresh array. Its elements can still alias the caller's objects.
			c.arguments.Add(p, nil)
			c.contents[p] = append(c.contents[p], args...)
			break
		}
		var arg *ast.Node
		if len(args) > 0 {
			arg, args = args[0], args[1:]
		}
		if init := p.Initializer(); init != nil && (arg == nil || !ast.IsObjectLiteralExpression(c.initializer(arg))) {
			c.arguments.Add(p, init)
		}
		c.arguments.Add(p, arg)
		if _, written := c.writes[returned]; !written && returned != nil && returned.ValueDeclaration() == p && p.Initializer() == nil && arg != nil {
			result = arg
		}
	}
	if call != nil && ast.IsCallExpression(call) {
		c.sources[call] = []*ast.Node{result}
	}
	return result
}

func singleExpression(body *ast.Node) *ast.Node {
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

// A type annotation can refer to a different implementation.
func (c *mutationIndex) functionDeclaration(expr *ast.Node) *ast.Node {
	tc := c.ctx.TypeChecker
	expr = c.initializer(expr)
	if ast.IsAccessExpression(expr) || ast.IsSpreadElement(expr) {
		obj := c.initializer(expr.Expression())
		key := "0"
		if ast.IsAccessExpression(expr) {
			name := ast.GetElementOrPropertyAccessName(expr)
			if name == nil {
				return nil
			}
			key = name.Text()
		}
		if c.assigned.Has(obj) {
			return nil
		}
		if ast.IsObjectLiteralExpression(obj) {
			if prop := tc.GetPropertyOfType(tc.GetTypeAtLocation(obj), key); prop != nil {
				return prop.ValueDeclaration()
			}
		} else if ast.IsArrayLiteralExpression(obj) {
			if item := elementAt(obj.Elements(), arrayIndex(key)); item != nil {
				expr = c.initializer(item)
			}
		}
	}
	if ast.IsFunctionExpressionOrArrowFunction(expr) {
		return expr
	}
	return utils.GetDeclaration(tc, expr)
}

func (c *mutationIndex) builtin(call, callee, receiver, decl *ast.Node) {
	args, name := call.Arguments(), ast.GetDeclarationName(decl)
	owner := decl.Parent
	if ast.IsModuleBlock(owner) {
		owner = owner.Parent
	}
	switch ast.GetDeclarationName(owner) {
	case "Array", "ReadonlyArray", "Map", "ReadonlyMap", "WeakMap", "Set", "ReadonlySet", "WeakSet":
		if receiver != nil {
			c.collection(call, callee, name)
		}
	case "CallableFunction":
		if len(args) == 0 || receiver == nil || name == "bind" && ast.IsVariableDeclaration(call.Parent) && c.unused(call.Parent) {
			return
		}
		fn := c.functionDeclaration(receiver)
		if name == "bind" && c.isBuiltinMethod(fn, "CallableFunction") {
			fn = c.functionDeclaration(args[0])
		}
		if c.isReadOnlyCall(fn) {
			if name == "bind" {
				c.readOnlyBinds.Add(call)
			}
			return
		}
		if name != "apply" {
			c.bind(call, fn, args[0], args[1:])
		} else if len(args) == 2 && ast.IsArrayLiteralExpression(args[1]) {
			c.bind(call, fn, args[0], args[1].Elements())
		} else {
			c.bind(call, nil, nil, args)
		}
	case "Reflect", "ObjectConstructor":
		if len(args) == 0 {
			return
		}
		m := mutation{receiver: args[0], values: args[1:]}
		switch name {
		case "apply":
			c.bind(call, nil, nil, args[1:])
		case "create":
			c.contents[call] = args
		case "assign", "defineProperties":
			c.sources[call] = args[:1]
			for _, source := range m.values {
				if !ast.IsObjectLiteralExpression(source) || !utils.Every(source.Properties(), ast.IsPropertyAssignment) {
					c.targets = append(c.targets, m)
					return
				}
				for _, prop := range source.Properties() {
					key := ast.TryGetPropertyNameOfBindingOrAssignmentElement(prop)
					c.targets = append(c.targets, mutation{receiver: m.receiver, key: key, values: []*ast.Node{prop.Initializer()}})
				}
			}
		case "set", "defineProperty", "deleteProperty":
			if name == "set" && len(args) > 3 {
				m.receiver = args[3]
			} else if name == "defineProperty" && ast.IsInterfaceDeclaration(owner) {
				c.sources[call] = args[:1]
			}
			if len(args) > 1 && ast.IsStringOrNumericLiteralLike(args[1]) {
				m.key, m.values = args[1], args[2:]
			}
			c.targets = append(c.targets, m)
		}
	}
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
	expr := singleExpression(body)
	return simpleParameters(decl) && (ast.IsBlock(body) && len(body.Statements()) == 0 || expr != nil && ast.IsDottedName(expr))
}

func (c *analysis) unused(decl *ast.Node) bool {
	return ast.IsIdentifier(decl.Name()) && ast.GetCombinedModifierFlags(decl)&ast.ModifierFlagsExport == 0 &&
		!c.ctx.TypeChecker.IsSymbolReferencedInFile(c.ctx.SourceFile, decl.Name().AsIdentifier(), c.ctx.TypeChecker.GetSymbolOfDeclaration(decl))
}

func (c *mutationIndex) collection(call, callee *ast.Node, name string) {
	array, args := callee.Expression(), call.Arguments()
	switch name {
	case "set", "add":
		c.sources[call] = []*ast.Node{array}
		fallthrough
	case "copyWithin", "fill", "pop", "push", "reverse", "shift", "sort", "splice", "unshift":
		c.targets = append(c.targets, mutation{receiver: array, values: args})
	}
	if items := c.selectedElements(array, name, args); items != nil {
		if name == "filter" || name == "slice" {
			c.contents[call] = items
		} else {
			c.sources[call] = items
		}
		return
	}
	switch name {
	case "slice", "filter", "splice", "copyWithin", "fill", "reverse", "sort", "values", "entries":
		c.contents[call] = []*ast.Node{callee}
	case "concat":
		c.contents[call] = append([]*ast.Node{callee}, args...)
	}
	if len(args) == 0 || c.isGlobal(args[0], "Boolean") {
		return
	}
	switch name {
	case "sort", "reduce", "reduceRight":
		c.bind(nil, c.functionDeclaration(args[0]), nil, []*ast.Node{callee, callee})
	case "forEach", "map", "filter", "some", "every", "find", "findIndex", "findLast", "findLastIndex":
		var thisArg *ast.Node
		if len(args) > 1 {
			thisArg = args[1]
		}
		element := callee
		if ast.IsArrayLiteralExpression(array) && len(array.Elements()) == 1 && !ast.IsSpreadElement(array.Elements()[0]) {
			element = array.Elements()[0]
		}
		source := c.bind(nil, c.functionDeclaration(args[0]), thisArg, []*ast.Node{element, callee, array})
		if name == "map" && source != nil {
			c.contents[call] = []*ast.Node{source}
		}
	}
}
