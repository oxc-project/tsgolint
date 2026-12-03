package utils

import (
	"strings"

	"github.com/microsoft/TypeScript/tsc/shim/ast"
	"github.com/microsoft/TypeScript/tsc/shim/checker"
	"github.com/microsoft/TypeScript/tsc/shim/jsnum"
)

type staticPrimitive struct {
	text     string
	number   jsnum.Number
	isNumber bool
}

func (value staticPrimitive) String() string {
	if value.isNumber {
		return value.number.String()
	}
	return value.text
}

// GetStaticStringValue returns String(value) for the string or number that eslint-utils'
// getStaticValue computes for node. It supports literals, templates, `+`, unary `+`/`-`, type
// assertions and constant variables, which covers the forms used as static property keys.
func GetStaticStringValue(typeChecker *checker.Checker, node *ast.Node) (string, bool) {
	value, ok := getStaticPrimitive(typeChecker, node, map[*ast.Node]struct{}{})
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

func getStaticPrimitive(typeChecker *checker.Checker, node *ast.Node, seen map[*ast.Node]struct{}) (staticPrimitive, bool) {
	node = ast.SkipOuterExpressions(node, ast.OEKAll)
	if node == nil {
		return staticPrimitive{}, false
	}

	switch node.Kind {
	case ast.KindStringLiteral, ast.KindNoSubstitutionTemplateLiteral:
		return staticPrimitive{text: node.Text()}, true
	case ast.KindNumericLiteral:
		return staticPrimitive{number: jsnum.FromString(node.Text()), isNumber: true}, true
	case ast.KindPrefixUnaryExpression:
		prefix := node.AsPrefixUnaryExpression()
		if prefix.Operator != ast.KindMinusToken && prefix.Operator != ast.KindPlusToken {
			return staticPrimitive{}, false
		}
		operand, ok := getStaticPrimitive(typeChecker, prefix.Operand, seen)
		if !ok {
			return staticPrimitive{}, false
		}
		number := operand.number
		if !operand.isNumber {
			number = jsnum.FromString(operand.text)
		}
		if prefix.Operator == ast.KindMinusToken {
			number = -number
		}
		return staticPrimitive{number: number, isNumber: true}, true
	case ast.KindTemplateExpression:
		template := node.AsTemplateExpression()
		var text strings.Builder
		text.WriteString(template.Head.Text())
		for _, span := range template.TemplateSpans.Nodes {
			value, ok := getStaticPrimitive(typeChecker, span.Expression(), seen)
			if !ok {
				return staticPrimitive{}, false
			}
			text.WriteString(value.String())
			text.WriteString(span.AsTemplateSpan().Literal.Text())
		}
		return staticPrimitive{text: text.String()}, true
	case ast.KindBinaryExpression:
		binary := node.AsBinaryExpression()
		if binary.OperatorToken.Kind != ast.KindPlusToken {
			return staticPrimitive{}, false
		}
		left, ok := getStaticPrimitive(typeChecker, binary.Left, seen)
		if !ok {
			return staticPrimitive{}, false
		}
		right, ok := getStaticPrimitive(typeChecker, binary.Right, seen)
		if !ok {
			return staticPrimitive{}, false
		}
		if left.isNumber && right.isNumber {
			return staticPrimitive{number: left.number + right.number, isNumber: true}, true
		}
		return staticPrimitive{text: left.String() + right.String()}, true
	case ast.KindIdentifier:
		initializer := GetConstantVariableInitializer(typeChecker, node)
		if initializer == nil {
			return staticPrimitive{}, false
		}
		if _, ok := seen[initializer]; ok {
			return staticPrimitive{}, false
		}
		seen[initializer] = struct{}{}
		defer delete(seen, initializer)
		return getStaticPrimitive(typeChecker, initializer, seen)
	}
	return staticPrimitive{}, false
}
