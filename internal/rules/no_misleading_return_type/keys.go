package no_misleading_return_type

import (
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/microsoft/TypeScript/tsc/shim/ast"
	"github.com/microsoft/TypeScript/tsc/shim/checker"
	"github.com/microsoft/TypeScript/tsc/shim/jsnum"
	"github.com/microsoft/TypeScript/tsc/shim/scanner"
	"github.com/microsoft/TypeScript/tsc/shim/stringutil"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

// Repeatedly doubling a constant can produce a huge key from a few lines of source.
const maxKeyBytes = 64 << 10

type keyKind uint8

const (
	unknownKey keyKind = iota
	scalarKey
	wellKnownSymbol
	registeredSymbol
	objectValue
	arrayValue
	otherLiteral
)

type keyValue struct {
	utils.StaticPrimitive
	kind    keyKind
	literal *keyLiteral
	origin  *ast.Node
}

// Spreads share their source. Copying each prefix of a spread chain takes quadratic space.
type keyLiteral struct {
	entries []keyEntry
	copies  []*keyLiteral
	length  int
}

type keyEntry struct {
	name   string
	value  keyValue
	start  uint32 // Flattened index in an array.
	spread bool
}

func textKey(kind keyKind, text string) keyValue {
	return keyValue{kind: kind, StaticPrimitive: utils.StaticPrimitive{Text: text}}
}

func numberKey(n jsnum.Number) keyValue {
	return keyValue{kind: scalarKey, StaticPrimitive: utils.StaticPrimitive{Number: n, IsNumber: true}}
}

func (c *analysis) memberName(node *ast.Node) (string, bool) {
	if name := ast.GetElementOrPropertyAccessName(node); name != nil {
		return name.Text(), true
	}
	if !ast.IsElementAccessExpression(node) {
		return "", false
	}
	value, ok := c.primitive(node.AsElementAccessExpression().ArgumentExpression)
	return value.String(), ok
}

func (c *analysis) primitive(node *ast.Node) (utils.StaticPrimitive, bool) {
	value := c.keyValue(node)
	return value.StaticPrimitive, value.kind == scalarKey
}

func (c *analysis) propertyName(name *ast.Node) keyValue {
	if text, ok := ast.TryGetTextOfPropertyName(name); ok {
		return textKey(scalarKey, text)
	}
	if ast.IsComputedPropertyName(name) {
		return c.keyValue(name.Expression())
	}
	return keyValue{}
}

// A source of Object.assign can have known fields even when eslint-utils
// would not use the object itself to compute an index.
func (c *analysis) keyValue(node *ast.Node) keyValue {
	value := c.staticValue(node)
	if value.origin != nil && c.nonStatic.Has(value.origin) {
		return keyValue{}
	}
	return value
}

func (c *analysis) staticValue(node *ast.Node) keyValue {
	node = unwrap(node)
	switch node.Kind {
	case ast.KindIdentifier:
		if c.isGlobal(node, "NaN") {
			return numberKey(jsnum.NaN())
		}
		return c.variableValue(node)
	case ast.KindObjectLiteralExpression:
		return c.literal(node, objectValue)
	case ast.KindArrayLiteralExpression:
		return c.literal(node, arrayValue)
	case ast.KindPropertyAccessExpression, ast.KindElementAccessExpression:
		receiver := node.Expression()
		if c.isGlobal(receiver, "Symbol") {
			t := c.ctx.TypeChecker.GetTypeAtLocation(node)
			if utils.IsTypeFlagSet(t, checker.TypeFlagsUniqueESSymbol) && utils.IsSymbolFromDefaultLibrary(c.ctx.Program, t.Symbol()) {
				return textKey(wellKnownSymbol, checker.GetPropertyNameFromType(t))
			}
		}
		if name, ok := c.memberName(node); ok {
			if name == "NaN" && c.isGlobal(receiver, "Number") {
				return numberKey(jsnum.NaN())
			}
			return c.keyValue(receiver).property(name)
		}
	case ast.KindCallExpression:
		return c.callValue(node)
	case ast.KindTrueKeyword, ast.KindFalseKeyword, ast.KindNullKeyword:
		return textKey(otherLiteral, scanner.TokenToString(node.Kind))
	case ast.KindBigIntLiteral:
		return textKey(otherLiteral, jsnum.ParseValidBigInt(node.Text()).String())
	case ast.KindConditionalExpression:
		expr := node.AsConditionalExpression()
		switch c.keyValue(expr.Condition) {
		case textKey(otherLiteral, "true"):
			return c.keyValue(expr.WhenTrue)
		case textKey(otherLiteral, "false"):
			return c.keyValue(expr.WhenFalse)
		}
	case ast.KindOmittedExpression:
		return textKey(otherLiteral, "undefined")
	case ast.KindRegularExpressionLiteral:
		return keyValue{kind: otherLiteral}
	default:
		if value, ok := utils.EvalStaticPrimitive(node, maxKeyBytes, c.primitive); ok {
			if ast.IsBinaryExpression(node) || ast.IsTemplateExpression(node) {
				value.Text = stringutil.CombineSurrogatePairs(value.Text)
			}
			return keyValue{kind: scalarKey, StaticPrimitive: value}
		}
	}
	return keyValue{}
}

func (c *analysis) variableValue(node *ast.Node) keyValue {
	tc := c.ctx.TypeChecker
	symbol := utils.GetVariableSymbol(tc, node)
	if tc.IsUndefinedSymbol(symbol) {
		return textKey(otherLiteral, "undefined")
	}
	if cached, seen := c.keys[symbol]; seen {
		return cached
	}
	decl := utils.GetVariableDeclaration(symbol, c.ctx.SourceFile)
	if _, written := c.writes[symbol]; written || decl == nil {
		return keyValue{}
	}
	if c.keys == nil {
		c.keys = make(map[*ast.Symbol]keyValue)
	}
	// Mark the binding before descending so cyclic initializers stay unknown.
	c.keys[symbol] = keyValue{}
	value := c.staticValue(decl.Initializer())
	c.keys[symbol] = value
	return value
}

func (c *analysis) literal(node *ast.Node, kind keyKind) keyValue {
	if c.effects.M != nil {
		c.computed = make(map[*ast.Node]*ast.Node)
		c.indexMutations()
	}
	if c.uncertain {
		return keyValue{}
	}
	nodes := ast.GetElementsOfBindingOrAssignmentPattern(node)
	lit := &keyLiteral{entries: make([]keyEntry, 0, len(nodes))}
	for _, item := range nodes {
		entry := keyEntry{start: uint32(lit.length)}
		switch item.Kind {
		case ast.KindSpreadAssignment, ast.KindSpreadElement:
			entry.value = c.keyValue(item.Expression())
			if entry.value.kind != kind {
				return keyValue{}
			}
			if kind == arrayValue && entry.value.literal.length == 0 {
				continue
			}
			entry.spread = true
			lit.length += entry.value.literal.length
		case ast.KindShorthandPropertyAssignment:
			entry.name = item.Name().Text()
			entry.value = c.keyValue(item.Name())
		case ast.KindGetAccessor, ast.KindPropertyAssignment:
			name := c.propertyName(item.Name())
			if name.kind == unknownKey && ast.IsComputedPropertyName(item.Name()) {
				if key := c.computed[item.Name().Expression()]; key != nil && ast.IsStringOrNumericLiteralLike(key) {
					name = c.keyValue(key)
					c.nonStatic.Add(node)
				}
			}
			if name.kind != scalarKey {
				return keyValue{}
			}
			entry.name = name.String()
			if item.Kind == ast.KindGetAccessor {
				entry.value = keyValue{kind: otherLiteral}
				c.nonStatic.Add(node)
			} else {
				entry.value = c.keyValue(item.Initializer())
			}
		default:
			entry.value = c.keyValue(item)
			lit.length++
		}
		if entry.value.kind == unknownKey || uint64(lit.length) > math.MaxUint32 {
			return keyValue{}
		}
		lit.entries = append(lit.entries, entry)
	}
	value := keyValue{kind: kind, literal: lit, origin: node}
	for _, m := range c.mutations.Get(node) {
		switch {
		case m == nil:
			return keyValue{}
		case kind == objectValue && (m.method == "assign" || m.method == "defineProperties"):
			source := c.staticValue(m.values[0])
			if source.kind != objectValue {
				return keyValue{}
			}
			lit.copies = append(lit.copies, source.literal)
		case m.key == nil || !ast.IsPropertyNameLiteral(m.key):
			return keyValue{}
		case len(m.values) == 1 && ast.IsStringOrNumericLiteralLike(m.values[0]) &&
			value.property(m.key.Text()) == c.keyValue(m.values[0]):
			continue
		case kind == arrayValue:
			return keyValue{}
		default:
			lit.entries = append(lit.entries, keyEntry{name: m.key.Text(), value: keyValue{kind: otherLiteral}})
		}
	}
	return value
}

// Later properties win. A shared spread only needs to be searched once per key.
func (lit *keyLiteral) lookup(name string, seen map[*keyLiteral]keyValue) keyValue {
	if v, ok := seen[lit]; ok {
		return v
	}
	var value keyValue
	for _, entry := range slices.Backward(lit.entries) {
		if entry.spread {
			value = entry.value.literal.lookup(name, seen)
		} else if entry.name == name {
			value = entry.value
		}
		if value.kind != unknownKey {
			break
		}
	}
	// A copy may shadow the original property. Only equal values are stable.
	for _, source := range lit.copies {
		if v := source.lookup(name, seen); v.kind != unknownKey && v != value {
			value = keyValue{kind: otherLiteral}
			break
		}
	}
	seen[lit] = value
	return value
}

func (lit *keyLiteral) at(index int) keyValue {
	if index < 0 || index >= lit.length {
		return keyValue{}
	}
	i := index
	if len(lit.entries) != lit.length {
		i = sort.Search(len(lit.entries), func(i int) bool { return int(lit.entries[i].start) > index }) - 1
	}
	entry := lit.entries[i]
	if entry.spread {
		return entry.value.literal.at(index - int(entry.start))
	}
	return entry.value
}

func arrayIndex(name string) int {
	i, err := strconv.Atoi(name)
	if err != nil || i < 0 || strconv.Itoa(i) != name {
		return -1
	}
	return i
}

func (value keyValue) property(name string) keyValue {
	switch {
	// eslint-utils builds objects by assignment, which invokes the inherited setter.
	case value.kind == objectValue && name != "__proto__":
		return value.literal.lookup(name, make(map[*keyLiteral]keyValue))
	case value.kind == arrayValue:
		if name == "length" {
			return numberKey(jsnum.Number(value.literal.length))
		}
		return value.literal.at(arrayIndex(name))
	case value.kind == scalarKey && !value.IsNumber:
		positions := ast.ComputePositionMap(value.Text)
		length := positions.UTF8ToUTF16(len(value.Text))
		if name == "length" {
			return numberKey(jsnum.Number(length))
		}
		if i := arrayIndex(name); i >= 0 && i < length {
			return stringSlice(value.Text, positions, i, i+1)
		}
	}
	return keyValue{}
}

func stringSlice(s string, positions *ast.PositionMap, start, end int) keyValue {
	if start >= end {
		return textKey(scalarKey, "")
	}
	from, to := positions.UTF16ToUTF8(start), positions.UTF16ToUTF8(end)
	// A cut inside a surrogate pair keeps just one UTF-16 code unit.
	var prefix, suffix string
	if !utf8.RuneStart(s[from]) {
		r, size := stringutil.DecodeJSStringRune(s[from-1:])
		_, low := stringutil.CodePointToSurrogatePair(r)
		prefix = stringutil.EncodeJSStringRune(low)
		from += size - 1
	}
	if to < len(s) && !utf8.RuneStart(s[to]) {
		to--
		r, _ := stringutil.DecodeJSStringRune(s[to:])
		high, _ := stringutil.CodePointToSurrogatePair(r)
		suffix = stringutil.EncodeJSStringRune(high)
	}
	return textKey(scalarKey, prefix+s[from:to]+suffix)
}

func (c *analysis) isGlobal(node *ast.Node, name string) bool {
	node = unwrap(node)
	if !ast.IsIdentifier(node) || node.Text() != name {
		return false
	}
	tc := c.ctx.TypeChecker
	global := tc.GetGlobalSymbol(name, ast.SymbolFlagsValue, nil)
	return global != nil && tc.GetSymbolAtLocation(node) == global
}

func (c *analysis) singleArgument(args []*ast.Node) keyValue {
	if len(args) == 1 {
		arg := args[0]
		if !ast.IsSpreadElement(arg) {
			return c.keyValue(arg)
		}
		if list := c.keyValue(arg.Expression()); list.kind == arrayValue && list.literal.length == 1 {
			return list.literal.at(0)
		}
	}
	return keyValue{}
}

func (c *analysis) callValue(node *ast.Node) keyValue {
	callee, args := unwrap(node.Expression()), node.Arguments()
	if c.isGlobal(callee, "String") {
		return c.singleArgument(args).asText(scalarKey)
	}
	if !ast.IsAccessExpression(callee) {
		return keyValue{}
	}
	name, _ := c.memberName(callee)
	receiver := callee.Expression()
	switch {
	case name == "for" && c.isGlobal(receiver, "Symbol"):
		return c.singleArgument(args).asText(registeredSymbol)
	case (name == "freeze" || name == "seal" || name == "preventExtensions") && c.isGlobal(receiver, "Object"):
		return c.singleArgument(args)
	}
	value := c.keyValue(receiver)
	switch {
	case value.kind == scalarKey && !value.IsNumber:
		return c.stringMethod(value.Text, name, args)
	case value.kind == arrayValue && name == "at":
		if arg := c.singleArgument(args); arg.IsNumber {
			return value.literal.at(relativeIndex(arg.Number, value.literal.length))
		}
	case value.kind == arrayValue && name == "join":
		arg := c.singleArgument(args)
		if len(args) == 0 || arg == textKey(otherLiteral, "undefined") {
			return value.literal.join(",")
		}
		if sep := arg.asText(scalarKey); sep.kind != unknownKey {
			return value.literal.join(sep.Text)
		}
	}
	return keyValue{}
}

func (c *analysis) stringMethod(s, name string, args []*ast.Node) keyValue {
	switch {
	case name == "slice" || name == "substring":
		positions := ast.ComputePositionMap(s)
		if start, end, ok := c.sliceBounds(name, args, positions.UTF8ToUTF16(len(s))); ok {
			return stringSlice(s, positions, start, end)
		}
	case name == "concat":
		var result strings.Builder
		if utils.AppendStaticString(&result, s, maxKeyBytes) && utils.Every(args, func(arg *ast.Node) bool {
			return c.keyValue(arg).appendText(&result)
		}) {
			return textKey(scalarKey, stringutil.CombineSurrogatePairs(result.String()))
		}
	case len(args) == 0:
		switch name {
		case "trim":
			s = strings.TrimFunc(s, utils.IsStrWhiteSpace)
		case "trimStart", "trimLeft":
			s = strings.TrimLeftFunc(s, utils.IsStrWhiteSpace)
		case "trimEnd", "trimRight":
			s = strings.TrimRightFunc(s, utils.IsStrWhiteSpace)
		case "toLowerCase":
			s = stringutil.ToLowerJS(s)
		case "toUpperCase":
			s = stringutil.ToUpperJS(s)
		default:
			return keyValue{}
		}
		return textKey(scalarKey, s)
	}
	return keyValue{}
}

func (lit *keyLiteral) join(sep string) keyValue {
	var result strings.Builder
	// Even an empty string can require exponentially many visits to repeated spreads.
	budget := 1 << 16
	var appendArray func(*keyLiteral, string) bool
	appendArray = func(array *keyLiteral, separator string) bool {
		return utils.Every(array.entries, func(entry keyEntry) bool {
			budget--
			if budget < 0 || entry.start > 0 && !utils.AppendStaticString(&result, separator, maxKeyBytes) {
				return false
			}
			v := entry.value
			if entry.spread {
				return appendArray(v.literal, separator)
			}
			if v.kind == arrayValue {
				return appendArray(v.literal, ",")
			}
			return v == textKey(otherLiteral, "null") || v == textKey(otherLiteral, "undefined") ||
				v.appendText(&result)
		})
	}
	if !appendArray(lit, sep) {
		return keyValue{}
	}
	return textKey(scalarKey, stringutil.CombineSurrogatePairs(result.String()))
}

func (c *analysis) sliceBounds(name string, args []*ast.Node, length int) (start, end int, ok bool) {
	bounds := [2]int{0, length}
	if len(args) > len(bounds) {
		return 0, 0, false
	}
	if name == "splice" && len(args) == 0 {
		return 0, 0, true
	}
	for i, arg := range args {
		if name == "splice" && !ast.IsPrimitiveLiteralValue(arg, false) {
			return 0, 0, false
		}
		n := c.keyValue(arg)
		if n == textKey(otherLiteral, "undefined") {
			continue
		}
		if !n.IsNumber {
			return 0, 0, false
		}
		if name == "substring" {
			n.Number = max(0, n.Number)
		} else if name == "splice" && i == 1 {
			n.Number = jsnum.Number(bounds[0]) + max(0, n.Number)
		}
		bounds[i] = max(0, relativeIndex(n.Number, length))
	}
	if name == "substring" && bounds[0] > bounds[1] {
		return bounds[1], bounds[0], true
	}
	return bounds[0], bounds[1], true
}

func relativeIndex(n jsnum.Number, length int) int {
	if n.IsNaN() {
		return 0
	}
	// Keep an out-of-range negative index distinct from zero for Array.at.
	index := int(max(-jsnum.Number(length)-1, min(n, jsnum.Number(length))))
	if index < 0 {
		return length + index
	}
	return index
}

func (value keyValue) appendText(b *strings.Builder) bool {
	part := value.asText(scalarKey)
	return part.kind != unknownKey && utils.AppendStaticString(b, part.Text, maxKeyBytes)
}

func (value keyValue) asText(kind keyKind) keyValue {
	if value.kind == scalarKey || (value.kind == otherLiteral && value.Text != "") {
		return textKey(kind, value.String())
	}
	return keyValue{}
}
