package utils

import (
	"math"
	"strings"

	"github.com/microsoft/TypeScript/tsc/shim/ast"
	"github.com/microsoft/TypeScript/tsc/shim/checker"
	"github.com/microsoft/TypeScript/tsc/shim/jsnum"
	"github.com/typescript-eslint/tsgolint/internal/collections"
)

// AppendStaticString appends s if the result fits in maxBytes.
func AppendStaticString(b *strings.Builder, s string, maxBytes int) bool {
	if len(s) > maxBytes-b.Len() {
		return false
	}
	b.WriteString(s)
	return true
}

type StaticPrimitive struct {
	Text     string
	Number   jsnum.Number
	IsNumber bool
}

func (value StaticPrimitive) String() string {
	if value.IsNumber {
		return value.Number.String()
	}
	return value.Text
}

// GetStaticStringValue returns String(value) for the string or number that eslint-utils'
// getStaticValue computes for node. It supports literals, templates, `+`, unary `+`/`-`, type
// assertions and constant variables, which covers the forms used as static property keys.
func GetStaticStringValue(typeChecker *checker.Checker, node *ast.Node) (string, bool) {
	var seen collections.Set[*ast.Node]
	var read func(*ast.Node) (StaticPrimitive, bool)
	read = func(node *ast.Node) (StaticPrimitive, bool) {
		node = ast.SkipOuterExpressions(node, ast.OEKAll)
		if !ast.IsIdentifier(node) {
			return EvalStaticPrimitive(node, math.MaxInt, read)
		}
		initializer := GetConstantVariableInitializer(typeChecker, node)
		if initializer == nil || !seen.AddIfAbsent(initializer) {
			return StaticPrimitive{}, false
		}
		defer seen.Delete(initializer)
		return read(initializer)
	}
	value, ok := read(node)
	if !ok {
		return "", false
	}
	return value.String(), true
}

// GetStaticMemberAccessValue ports typescript-eslint's getStaticMemberAccessValue for property
// and element access expressions.
func GetStaticMemberAccessValue(typeChecker *checker.Checker, node *ast.Node) (string, bool) {
	switch node.Kind {
	case ast.KindPropertyAccessExpression:
		return node.Name().Text(), true
	case ast.KindElementAccessExpression:
		return GetStaticStringValue(typeChecker, node.AsElementAccessExpression().ArgumentExpression)
	}
	return "", false
}

// EvalStaticPrimitive evaluates string and number expressions using read for their operands.
func EvalStaticPrimitive(node *ast.Node, maxBytes int, read func(*ast.Node) (StaticPrimitive, bool)) (StaticPrimitive, bool) {
	switch node.Kind {
	case ast.KindStringLiteral, ast.KindNoSubstitutionTemplateLiteral:
		return StaticPrimitive{Text: node.Text()}, true
	case ast.KindNumericLiteral:
		return StaticPrimitive{Number: jsnum.FromString(node.Text()), IsNumber: true}, true
	case ast.KindPrefixUnaryExpression:
		prefix := node.AsPrefixUnaryExpression()
		if prefix.Operator != ast.KindMinusToken && prefix.Operator != ast.KindPlusToken {
			return StaticPrimitive{}, false
		}
		operand, ok := read(prefix.Operand)
		if !ok {
			return StaticPrimitive{}, false
		}
		number := operand.Number
		if !operand.IsNumber {
			number = jsnum.FromString(operand.Text)
		}
		if prefix.Operator == ast.KindMinusToken {
			number = -number
		}
		return StaticPrimitive{Number: number, IsNumber: true}, true
	case ast.KindTemplateExpression:
		template := node.AsTemplateExpression()
		var text strings.Builder
		if !AppendStaticString(&text, template.Head.Text(), maxBytes) {
			return StaticPrimitive{}, false
		}
		for _, span := range template.TemplateSpans.Nodes {
			value, ok := read(span.Expression())
			if !ok || !AppendStaticString(&text, value.String(), maxBytes) ||
				!AppendStaticString(&text, span.AsTemplateSpan().Literal.Text(), maxBytes) {
				return StaticPrimitive{}, false
			}
		}
		return StaticPrimitive{Text: text.String()}, true
	case ast.KindBinaryExpression:
		binary := node.AsBinaryExpression()
		if binary.OperatorToken.Kind != ast.KindPlusToken {
			return StaticPrimitive{}, false
		}
		left, ok := read(binary.Left)
		if !ok {
			return StaticPrimitive{}, false
		}
		right, ok := read(binary.Right)
		if !ok {
			return StaticPrimitive{}, false
		}
		if left.IsNumber && right.IsNumber {
			return StaticPrimitive{Number: left.Number + right.Number, IsNumber: true}, true
		}
		l, r := left.String(), right.String()
		if len(l) > maxBytes-len(r) {
			return StaticPrimitive{}, false
		}
		return StaticPrimitive{Text: l + r}, true
	}
	return StaticPrimitive{}, false
}
