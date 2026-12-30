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
	"github.com/typescript-eslint/tsgolint/internal/collections"
	"github.com/typescript-eslint/tsgolint/internal/utils"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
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
}

// Spreads share their source. Copying each prefix of a spread chain takes quadratic space.
type keyLiteral struct {
	node    *ast.Node
	entries []keyEntry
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

// A parameter typed 'id' has a literal type but no static initializer.
func (c *analysis) keyValue(node *ast.Node) keyValue {
	node = ast.SkipOuterExpressions(node, ast.OEKAll)
	switch node.Kind {
	case ast.KindIdentifier:
		return c.variableValue(node)
	case ast.KindObjectLiteralExpression:
		return c.literal(node, objectValue)
	case ast.KindArrayLiteralExpression:
		return c.literal(node, arrayValue)
	case ast.KindPropertyAccessExpression, ast.KindElementAccessExpression:
		if c.isGlobal(node.Expression(), "Symbol") {
			t := c.ctx.TypeChecker.GetTypeAtLocation(node)
			if utils.IsTypeFlagSet(t, checker.TypeFlagsUniqueESSymbol) && utils.IsSymbolFromDefaultLibrary(c.ctx.Program, t.Symbol()) {
				return textKey(wellKnownSymbol, checker.GetPropertyNameFromType(t))
			}
		}
		if name, ok := c.memberName(node); ok {
			return c.keyValue(node.Expression()).property(name)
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
			return keyValue{kind: scalarKey, StaticPrimitive: value}
		}
	}
	return keyValue{}
}

func (c *analysis) variableValue(node *ast.Node) keyValue {
	tc := c.ctx.TypeChecker
	symbol := utils.GetVariableSymbol(tc, node)
	if symbol != nil && symbol == tc.GetUndefinedSymbol() {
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
	value := c.keyValue(decl.Initializer())
	c.keys[symbol] = value
	return value
}

func (c *analysis) literal(node *ast.Node, kind keyKind) keyValue {
	if len(c.targets) != 0 || len(c.calls) != 0 {
		c.indexMutations()
	}
	if c.mutations.Has(node) {
		return keyValue{}
	}
	nodes := ast.GetElementsOfBindingOrAssignmentPattern(node)
	lit := &keyLiteral{node: node, entries: make([]keyEntry, 0, len(nodes))}
	for _, item := range nodes {
		entry := keyEntry{start: uint32(lit.length)}
		switch item.Kind {
		case ast.KindSpreadAssignment, ast.KindSpreadElement:
			entry.spread = true
			item = item.Expression()
		case ast.KindShorthandPropertyAssignment:
			item = item.Name()
			entry.name = item.Text()
		case ast.KindPropertyAssignment:
			name := c.propertyName(item.Name())
			if name.kind != scalarKey {
				return keyValue{}
			}
			entry.name = name.String()
			item = item.Initializer()
		}
		entry.value = c.keyValue(item)
		if entry.value.kind == unknownKey || entry.spread && entry.value.kind != kind {
			return keyValue{}
		}
		if entry.spread && len(entry.value.literal.entries) == 0 {
			continue
		}
		if kind == arrayValue {
			width := 1
			if entry.spread {
				width = entry.value.literal.length
			}
			lit.length += width
			if uint64(lit.length) > math.MaxUint32 {
				return keyValue{}
			}
		}
		lit.entries = append(lit.entries, entry)
	}
	return keyValue{kind: kind, literal: lit}
}

// Later properties win. A shared spread only needs to be searched once per key.
func (lit *keyLiteral) lookup(name string, seen *collections.Set[*keyLiteral]) keyValue {
	if !seen.AddIfAbsent(lit) {
		return keyValue{}
	}
	for _, entry := range slices.Backward(lit.entries) {
		if entry.spread {
			if value := entry.value.literal.lookup(name, seen); value.kind != unknownKey {
				return value
			}
		} else if entry.name == name {
			return entry.value
		}
	}
	return keyValue{}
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

func (value keyValue) property(name string) keyValue {
	if value.kind == objectValue {
		// eslint-utils builds objects by assignment, which invokes the inherited setter.
		if name == "__proto__" {
			return keyValue{}
		}
		return value.literal.lookup(name, &collections.Set[*keyLiteral]{})
	}
	if value.kind != arrayValue && (value.kind != scalarKey || value.IsNumber) {
		return keyValue{}
	}
	if name == "length" {
		var n int
		if value.kind == arrayValue {
			n = value.literal.length
		} else {
			n = ast.ComputePositionMap(value.Text).UTF8ToUTF16(len(value.Text))
		}
		return keyValue{kind: scalarKey, StaticPrimitive: utils.StaticPrimitive{Number: jsnum.Number(n), IsNumber: true}}
	}
	index, err := strconv.Atoi(name)
	if err != nil || index < 0 || strconv.Itoa(index) != name {
		return keyValue{}
	}
	if value.kind == arrayValue {
		return value.literal.at(index)
	}
	if index >= len(value.Text) {
		return keyValue{}
	}
	return stringSlice(value.Text, ast.ComputePositionMap(value.Text), index, index+1)
}

func stringSlice(s string, positions *ast.PositionMap, start, end int) keyValue {
	if start >= end {
		return textKey(scalarKey, "")
	}
	// A UTF-16 boundary inside a surrogate pair has no corresponding UTF-8 boundary.
	from, to := positions.UTF16ToUTF8(start), positions.UTF16ToUTF8(end)
	if to > len(s) || !utf8.RuneStart(s[from]) || to < len(s) && !utf8.RuneStart(s[to]) {
		return keyValue{}
	}
	return textKey(scalarKey, s[from:to])
}

func (c *analysis) isGlobal(node *ast.Node, name string) bool {
	node = ast.SkipOuterExpressions(node, ast.OEKAll)
	if !ast.IsIdentifier(node) || node.Text() != name {
		return false
	}
	tc := c.ctx.TypeChecker
	global := tc.GetGlobalSymbol(name, ast.SymbolFlagsValue, nil)
	return global != nil && tc.GetSymbolAtLocation(node) == global
}

func (c *analysis) singleArgument(args []*ast.Node) keyValue {
	if len(args) != 1 {
		return keyValue{}
	}
	if !ast.IsSpreadElement(args[0]) {
		return c.keyValue(args[0])
	}
	if list := c.keyValue(args[0].Expression()); list.kind == arrayValue && list.literal.length == 1 {
		return list.literal.at(0)
	}
	return keyValue{}
}

func (c *analysis) callValue(node *ast.Node) keyValue {
	callee := ast.SkipOuterExpressions(node.Expression(), ast.OEKAll)
	args := node.Arguments()
	if c.isGlobal(callee, "String") {
		return c.singleArgument(args).asText(scalarKey)
	}
	if !ast.IsAccessExpression(callee) {
		return keyValue{}
	}
	name, _ := c.memberName(callee)
	receiver := callee.Expression()
	switch name {
	case "for":
		if c.isGlobal(receiver, "Symbol") {
			return c.singleArgument(args).asText(registeredSymbol)
		}
	case "freeze", "seal", "preventExtensions":
		if c.isGlobal(receiver, "Object") {
			return c.singleArgument(args)
		}
	case "at", "join":
		value := c.keyValue(receiver)
		if value.kind != arrayValue || len(args) > 1 {
			return keyValue{}
		}
		arg := c.singleArgument(args)
		if name == "at" {
			if arg.IsNumber && arg.Number.Abs().Floor() <= jsnum.Number(value.literal.length) {
				return value.literal.at(relativeIndex(arg.Number, value.literal.length))
			}
		} else if len(args) == 0 || arg == textKey(otherLiteral, "undefined") {
			return value.literal.join(",")
		} else if sep := arg.asText(scalarKey); sep.kind != unknownKey {
			return value.literal.join(sep.Text)
		}
	default:
		if v := c.keyValue(receiver); v.kind == scalarKey && !v.IsNumber {
			return c.stringMethod(v.Text, name, args)
		}
	}
	return keyValue{}
}

func (c *analysis) stringMethod(s, name string, args []*ast.Node) keyValue {
	switch name {
	case "slice", "substring":
		return c.sliceKey(s, name, args)
	case "concat":
		var result strings.Builder
		if utils.AppendStaticString(&result, s, maxKeyBytes) && utils.Every(args, func(arg *ast.Node) bool {
			return c.keyValue(arg).appendText(&result)
		}) {
			return textKey(scalarKey, result.String())
		}
		return keyValue{}
	}
	if len(args) != 0 {
		return keyValue{}
	}
	switch name {
	case "trim":
		s = strings.TrimFunc(s, utils.IsStrWhiteSpace)
	case "trimStart", "trimLeft":
		s = strings.TrimLeftFunc(s, utils.IsStrWhiteSpace)
	case "trimEnd", "trimRight":
		s = strings.TrimRightFunc(s, utils.IsStrWhiteSpace)
	case "toLowerCase":
		s = cases.Lower(language.Und).String(s)
	case "toUpperCase":
		s = cases.Upper(language.Und).String(s)
	default:
		return keyValue{}
	}
	return textKey(scalarKey, s)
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
			switch {
			case entry.spread:
				return appendArray(v.literal, separator)
			case v.kind == arrayValue:
				return appendArray(v.literal, ",")
			case v == textKey(otherLiteral, "null"), v == textKey(otherLiteral, "undefined"):
				return true
			default:
				return v.appendText(&result)
			}
		})
	}
	if !appendArray(lit, sep) {
		return keyValue{}
	}
	return textKey(scalarKey, result.String())
}

func (c *analysis) sliceKey(s, name string, args []*ast.Node) keyValue {
	positions := ast.ComputePositionMap(s)
	length := positions.UTF8ToUTF16(len(s))
	bounds := [2]int{0, length}
	if len(args) > len(bounds) {
		return keyValue{}
	}
	for i, arg := range args {
		n := c.keyValue(arg)
		if n == textKey(otherLiteral, "undefined") {
			continue
		}
		if !n.IsNumber || n.Number.IsNaN() {
			return keyValue{}
		}
		if name == "substring" {
			n.Number = max(0, n.Number)
		}
		bounds[i] = relativeIndex(n.Number, length)
	}
	if name == "substring" && bounds[0] > bounds[1] {
		bounds[0], bounds[1] = bounds[1], bounds[0]
	}
	return stringSlice(s, positions, bounds[0], bounds[1])
}

func relativeIndex(n jsnum.Number, length int) int {
	index := int(max(-jsnum.Number(length), min(n, jsnum.Number(length))))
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
