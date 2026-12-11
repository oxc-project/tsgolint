package no_base_to_string

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

func FlatMap[A, B any](input []A, f func(A) []B) []B {
	var result []B
	for _, v := range input {
		result = append(result, f(v)...)
	}
	return result
}
func TestNoBaseToStringRule(t *testing.T) {
	t.Parallel()
	literalListBasic := []string{
		"''",
		"'text'",
		"true",
		"false",
		"1",
		"1n",
		"[]",
		"/regex/",
	}

	literalListNeedParen := []string{
		"__dirname === 'foobar'",
		"{}.constructor()",
		"() => {}",
		"function() {}",
	}

	literalList := slices.Concat(literalListBasic, literalListNeedParen)

	literalListWrapped := slices.Concat(
		literalListBasic,
		utils.Map(literalListNeedParen, func(l string) string { return fmt.Sprintf("(%v)", l) }),
	)

	extraValid := utils.Map(slices.Concat(
		// template
		utils.Map(literalList, func(i string) string {
			return fmt.Sprintf("`${%v}`;", i)
		}),

		// operator + +=
		FlatMap(literalListWrapped, func(l string) []string {
			return utils.Map(literalListWrapped, func(r string) string {
				return fmt.Sprintf("%v + %v;", l, r)
			})
		}),

		// toString()
		utils.Map(literalListWrapped, func(i string) string {
			if i == "1" {
				i = "(1)"
			}
			return fmt.Sprintf("%v.toString();", i)
		}),

		// variable toString() and template
		utils.Map(literalList, func(i string) string {
			return `
        let value = ` + i + `;
        value.toString();
        let text = ` + "`${value}`;\n"
		}),

		// String()
		utils.Map(literalList, func(i string) string { return "String(" + i + ");" }),
	), func(s string) rule_tester.ValidTestCase {
		return rule_tester.ValidTestCase{
			Code: s,
		}
	})

	// Every `"a0" | alias` is a union of its own, so no tuple reaches the alias
	// itself again. A certainty computed again on every path into the cycle
	// takes more than 16! steps.
	tuplesThroughTheirOwnUnions := func(alias string) string {
		members := make([]string, 16)
		for i := range members {
			members[i] = fmt.Sprintf(`["a%d" | %s, "b%d" | %s]`, i, alias, i, alias)
		}
		return strings.Join(members, " | ")
	}

	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.minimal.json", t, &NoBaseToStringRule, slices.Concat(
		extraValid,
		[]rule_tester.ValidTestCase{

			{Code: `
type Useful = ` + tuplesThroughTheirOwnUnions("Useful") + `;
declare const useful: Useful;
String(useful);
` + "`${useful}`" + `;
    `},

			{Code: `
declare const a: {
  [Symbol.toPrimitive](): string;
};

` + "`${a}`" + `;
    `},
			{Code: `
declare const a: {
  valueOf(): string;
};

` + "`${a}`" + `;
    `},
			{Code: `
function someFunction() {}
someFunction.toString();
let text = ` + "`" + `${someFunction}` + "`" + `;
    `},
			{Code: `
function someFunction() {}
someFunction.toLocaleString();
let text = ` + "`" + `${someFunction}` + "`" + `;
    `},
			{Code: "unknownObject.toString();"},
			{Code: "unknownObject.toLocaleString();"},
			{Code: "unknownObject.someOtherMethod();"},
			{Code: `
class CustomToString {
  toString() {
    return 'Hello, world!';
  }
}
'' + new CustomToString();
    `},
			{Code: `
class Foo {
  toString(): string;
  toString(options: { verbose: boolean }): string;
  toString(options?: { verbose: boolean }) {
    return 'Hello, world!';
  }
}
'' + new Foo();
    `},
			{Code: `
class Foo {
  valueOf() {
    return 1;
  }
}
'' + new Foo();
    `},
			{Code: `
const literalWithToString = {
  toString: () => 'Hello, world!',
};
'' + literalWithToString;
    `},
			{Code: `
const printer = (inVar: string | number | boolean) => {
  inVar.toString();
};
printer('');
printer(1);
printer(true);
    `},
			{Code: `
const printer = (inVar: string | number | boolean) => {
  inVar.toLocaleString();
};
printer('');
printer(1);
printer(true);
    `},
			{Code: "let _ = {} * {};"},
			{Code: "let _ = {} / {};"},
			{Code: "let _ = ({} *= {});"},
			{Code: "let _ = ({} /= {});"},
			{Code: "let _ = ({} = {});"},
			{Code: "let _ = {} == {};"},
			{Code: "let _ = {} === {};"},
			{Code: "let _ = {} in {};"},
			{Code: "let _ = {} & {};"},
			{Code: "let _ = {} ^ {};"},
			{Code: "let _ = {} << {};"},
			{Code: "let _ = {} >> {};"},
			{Code: `
function tag() {}
tag` + "`" + `${{}}` + "`" + `;
    `},
			{Code: `
      function tag() {}
      tag` + "`" + `${{}}` + "`" + `;
    `},
			{Code: `
      interface Brand {}
      function test(v: string & Brand): string {
        return ` + "`" + `${v}` + "`" + `;
      }
    `},
			{Code: "'' += new Error();"},
			{Code: "'' += new URL();"},
			{Code: "'' += new URLSearchParams();"},
			{Code: `
Number(1);
    `},
			{
				Code:    "String(/regex/);",
				Options: NoBaseToStringOptions{IgnoredTypeNames: []string{"RegExp"}},
			},
			{
				Code: `
type Foo = { a: string } | { b: string };
declare const foo: Foo;
String(foo);
      `,
				Options: NoBaseToStringOptions{IgnoredTypeNames: []string{"Foo"}},
			},
			{
				Code: `
interface MyError<T> {}
declare const error: MyError<number>;
error.toString();
      `,
				Options: NoBaseToStringOptions{IgnoredTypeNames: []string{"MyError"}},
			},
			{
				Code: `
type MyError<T> = {};
declare const error: MyError<number>;
error.toString();
      `,
				Options: NoBaseToStringOptions{IgnoredTypeNames: []string{"MyError"}},
			},
			{
				Code: `
class MyError<T> {}
declare const error: MyError<number>;
error.toString();
      `,
				Options: NoBaseToStringOptions{IgnoredTypeNames: []string{"MyError"}},
			},
			{
				Code: `
interface Animal {}
interface Serializable {}
interface Cat extends Animal, Serializable {}

declare const whiskers: Cat;
whiskers.toString();
      `,
				Options: NoBaseToStringOptions{IgnoredTypeNames: []string{"Animal"}},
			},
			{Code: `
interface MyError extends Error {}

declare const error: MyError;
error.toString();
      `},
			{Code: `
class BaseError extends Error {
  code?: string;
}

class Boom<T> extends BaseError {
  details: T;
}

function bar<T>(error: Boom<T>) {
  console.log(error.toString());
}
      `},
			{
				Code: `
class UnknownBase {}
class CustomError extends UnknownBase {}

declare const err: CustomError;
err.toString();
      `,
				Options: NoBaseToStringOptions{IgnoredTypeNames: []string{"UnknownBase"}},
			},
			{
				Code: `
interface Animal {}
interface Dog extends Animal {}
interface Cat extends Animal {}

declare const dog: Dog;
declare const cat: Cat;
cat.toString();
      `,
				Options: NoBaseToStringOptions{IgnoredTypeNames: []string{"Animal"}},
			},
			// TODO(port): this is invalid ts file (with lib)
			{Code: `
function String(value) {
  return value;
}
declare const myValue: object;
String(myValue);
`, Skip: true},
			{Code: `
import { String } from 'foo';
String({});
    `},
			{Code: `
declare module 'guid' {
  export function toString(id: number): string;
  export function toString(id: number, format: string): string;
}
import * as GUID from 'guid';
GUID.toString(123);
    `},
			{Code: `
['foo', 'bar'].join('');
    `},
			{Code: `
([{ foo: 'foo' }, 'bar'] as string[]).join('');
    `},
			{Code: `
function foo<T extends string>(array: T[]) {
  return array.join();
}
    `},
			{Code: `
class Foo {
  toString() {
    return '';
  }
}
[new Foo()].join();
    `},
			{Code: `
class Foo {
  join() {}
}
const foo = new Foo();
foo.join();
    `},
			{Code: `
declare const array: string[];
array.join('');
    `},
			{Code: `
class Foo {
  foo: string;
}
declare const array: (string & Foo)[];
array.join('');
    `},
			{Code: `
class Foo {
  foo: string;
}
class Bar {
  bar: string;
}
declare const array: (string & Foo)[] | (string & Bar)[];
array.join('');
    `},
			{Code: `
class Foo {
  foo: string;
}
class Bar {
  bar: string;
}
declare const array: (string & Foo)[] & (string & Bar)[];
array.join('');
    `},
			{Code: `
class Foo {
  foo: string;
}
class Bar {
  bar: string;
}
declare const tuple: [string & Foo, string & Bar];
tuple.join('');
    `},
			{Code: `
class Foo {
  foo: string;
}
declare const tuple: [string] & [Foo];
tuple.join('');
    `},
			{Code: `
String(['foo', 'bar']);
    `},
			{Code: `
String([{ foo: 'foo' }, 'bar'] as string[]);
    `},
			{Code: `
function foo<T extends string>(array: T[]) {
  return String(array);
}
    `},
			{Code: `
class Foo {
  toString() {
    return '';
  }
}
String([new Foo()]);
    `},
			{Code: `
declare const array: string[];
String(array);
    `},
			{Code: `
class Foo {
  foo: string;
}
declare const array: (string & Foo)[];
String(array);
    `},
			{Code: `
class Foo {
  foo: string;
}
class Bar {
  bar: string;
}
declare const array: (string & Foo)[] | (string & Bar)[];
String(array);
    `},
			{Code: `
class Foo {
  foo: string;
}
class Bar {
  bar: string;
}
declare const array: (string & Foo)[] & (string & Bar)[];
String(array);
    `},
			{Code: `
class Foo {
  foo: string;
}
class Bar {
  bar: string;
}
declare const tuple: [string & Foo, string & Bar];
String(tuple);
    `},
			{Code: `
class Foo {
  foo: string;
}
declare const tuple: [string] & [Foo];
String(tuple);
    `},
			{Code: `
['foo', 'bar'].toString();
    `},
			{Code: `
([{ foo: 'foo' }, 'bar'] as string[]).toString();
    `},
			{Code: `
function foo<T extends string>(array: T[]) {
  return array.toString();
}
    `},
			{Code: `
class Foo {
  toString() {
    return '';
  }
}
[new Foo()].toString();
    `},
			{Code: `
declare const array: string[];
array.toString();
    `},
			{Code: `
class Foo {
  foo: string;
}
declare const array: (string & Foo)[];
array.toString();
    `},
			{Code: `
class Foo {
  foo: string;
}
class Bar {
  bar: string;
}
declare const array: (string & Foo)[] | (string & Bar)[];
array.toString();
    `},
			{Code: `
class Foo {
  foo: string;
}
class Bar {
  bar: string;
}
declare const array: (string & Foo)[] & (string & Bar)[];
array.toString();
    `},
			{Code: `
class Foo {
  foo: string;
}
class Bar {
  bar: string;
}
declare const tuple: [string & Foo, string & Bar];
tuple.toString();
    `},
			{Code: `
class Foo {
  foo: string;
}
declare const tuple: [string] & [Foo];
tuple.toString();
    `},
			{Code: `
` + "`" + `${['foo', 'bar']}` + "`" + `;
    `},
			{Code: `
` + "`" + `${[{ foo: 'foo' }, 'bar'] as string[]}` + "`" + `;
    `},
			{Code: `
function foo<T extends string>(array: T[]) {
  return ` + "`" + `${array}` + "`" + `;
}
    `},
			{Code: `
class Foo {
  toString() {
    return '';
  }
}
` + "`" + `${[new Foo()]}` + "`" + `;
    `},
			{Code: `
declare const array: string[];
` + "`" + `${array}` + "`" + `;
    `},
			{Code: `
class Foo {
  foo: string;
}
declare const array: (string & Foo)[];
` + "`" + `${array}` + "`" + `;
    `},
			{Code: `
class Foo {
  foo: string;
}
class Bar {
  bar: string;
}
declare const array: (string & Foo)[] | (string & Bar)[];
` + "`" + `${array}` + "`" + `;
    `},
			{Code: `
class Foo {
  foo: string;
}
class Bar {
  bar: string;
}
declare const array: (string & Foo)[] & (string & Bar)[];
` + "`" + `${array}` + "`" + `;
    `},
			{Code: `
class Foo {
  foo: string;
}
class Bar {
  bar: string;
}
declare const tuple: [string & Foo, string & Bar];
` + "`" + `${tuple}` + "`" + `;
    `},
			{Code: `
class Foo {
  foo: string;
}
declare const tuple: [string] & [Foo];
` + "`" + `${tuple}` + "`" + `;
    `},
			{Code: `
let objects = [{}, {}];
String(...objects);
    `},
			{Code: `
type Constructable<Entity> = abstract new (...args: any[]) => Entity;

interface GuildChannel {
  toString(): ` + "`" + `<#${string}>` + "`" + `;
}

declare const foo: Constructable<GuildChannel & { bar: 1 }>;
class ExtendedGuildChannel extends foo {}
declare const bb: ExtendedGuildChannel;
bb.toString();
    `},
			{Code: `
type Constructable<Entity> = abstract new (...args: any[]) => Entity;

interface GuildChannel {
  toString(): ` + "`" + `<#${string}>` + "`" + `;
}

declare const foo: Constructable<{ bar: 1 } & GuildChannel>;
class ExtendedGuildChannel extends foo {}
declare const bb: ExtendedGuildChannel;
bb.toString();
    `},
			{Code: `
type Value = string | Value[];
declare const v: Value;

String(v);
    `},
			{Code: `
type Value = (string | Value)[];
declare const v: Value;

String(v);
    `},
			{Code: `
type Value = Value[];
declare const v: Value;

String(v);
    `},
			{Code: `
type Value = [Value];
declare const v: Value;

String(v);
    `},
			{Code: `
declare const v: ('foo' | 'bar')[][];
String(v);
    `},
			// unknown type - valid by default (checkUnknown: false)
			{Code: "declare const x: unknown;\n`${x})`;\n"},
			{Code: "declare const x: unknown;\nx.toString();\n"},
			{Code: "declare const x: unknown;\nx.toLocaleString();\n"},
			{Code: "declare const x: unknown;\n'' + x;\n"},
			{Code: "declare const x: unknown;\nString(x);\n"},
			{Code: "declare const x: unknown;\n'' += x;\n"},
			// unconstrained generic - valid by default (checkUnknown: false)
			{Code: "function foo<T>(x: T) {\n  String(x);\n}\n"},
			// any type - always valid
			{Code: "declare const x: any;\n`${x})`;\n"},
			{Code: "declare const x: any;\nx.toString();\n"},
			{Code: "declare const x: any;\nx.toLocaleString();\n"},
			{Code: "declare const x: any;\n'' + x;\n"},
			{Code: "declare const x: any;\nString(x);\n"},
			{Code: "declare const x: any;\n'' += x;\n"},
			// class extending a type in ignoredTypeNames(like Error) should be valid
			{
				Code: `
class Foo extends Error {}
let x = new Foo();
x.toString();`,
			},
			{
				Code: `
class Foo<T> extends Error {}
let x = new Foo();
x.toString();`,
			},
			{
				Code: `
const obj = { id: 1 };
(obj?.toString)();
(obj?.toLocaleString)();
([obj]?.join)();
`,
			},
			{
				Code: `
function format(String: StringConstructor) {
  return String({ id: 1 });
}
function outer() {
  const String = globalThis.String;
  return () => String({ id: 2 });
}
`,
			},
		}), []rule_tester.InvalidTestCase{
		// Tests with checkUnknown: true
		{
			Code: `
declare const x: unknown;
` + "`" + `${x})` + "`" + `;
      `,
			Options: NoBaseToStringOptions{CheckUnknown: true},
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
declare const x: unknown;
x.toString();
      `,
			Options: NoBaseToStringOptions{CheckUnknown: true},
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
declare const x: unknown;
x.toLocaleString();
      `,
			Options: NoBaseToStringOptions{CheckUnknown: true},
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
declare const x: unknown;
'' + x;
      `,
			Options: NoBaseToStringOptions{CheckUnknown: true},
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
declare const x: unknown;
String(x);
      `,
			Options: NoBaseToStringOptions{CheckUnknown: true},
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
declare const x: unknown;
'' += x;
      `,
			Options: NoBaseToStringOptions{CheckUnknown: true},
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
function foo<T>(x: T) {
  String(x);
}
      `,
			Options: NoBaseToStringOptions{CheckUnknown: true},
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: "`${{}})`;",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: "({}).toString();",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: "({}).toLocaleString();",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: "'' + {};",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: "String({});",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: "'' += {};",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
        let someObjectOrString = Math.random() ? { a: true } : 'text';
        someObjectOrString.toString();
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
        let someObjectOrString = Math.random() ? { a: true } : 'text';
        someObjectOrString.toLocaleString();
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
        let someObjectOrString = Math.random() ? { a: true } : 'text';
        someObjectOrString + '';
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
        let someObjectOrObject = Math.random() ? { a: true, b: true } : { a: true };
        someObjectOrObject.toString();
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
        let someObjectOrObject = Math.random() ? { a: true, b: true } : { a: true };
        someObjectOrObject.toLocaleString();
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
        let someObjectOrObject = Math.random() ? { a: true, b: true } : { a: true };
        someObjectOrObject + '';
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
        interface A {}
        interface B {}
        function test(intersection: A & B): string {
          return ` + "`" + `${intersection}` + "`" + `;
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
class Foo {
  foo: string;
}
declare const foo: string | Foo;
` + "`" + `${foo}` + "`" + `;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
class Foo {
  foo: string;
}
class Bar {
  bar: string;
}
declare const foo: Bar | Foo;
` + "`" + `${foo}` + "`" + `;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
class Foo {
  foo: string;
}
class Bar {
  bar: string;
}
declare const foo: Bar & Foo;
` + "`" + `${foo}` + "`" + `;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
        [{}, {}].join('');
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseArrayJoin",
				},
			},
		},
		{
			Code: `
        const array = [{}, {}];
        array.join('');
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseArrayJoin",
				},
			},
		},
		{
			Code: `
        class A {
          a: string;
        }
        [new A(), 'str'].join('');
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseArrayJoin",
				},
			},
		},
		{
			Code: `
        class Foo {
          foo: string;
        }
        declare const array: (string | Foo)[];
        array.join('');
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseArrayJoin",
				},
			},
		},
		{
			Code: `
        class Foo {
          foo: string;
        }
        declare const array: (string & Foo) | (string | Foo)[];
        array.join('');
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseArrayJoin",
				},
			},
		},
		{
			Code: `
        class Foo {
          foo: string;
        }
        class Bar {
          bar: string;
        }
        declare const array: Foo[] & Bar[];
        array.join('');
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseArrayJoin",
				},
			},
		},
		{
			Code: `
        class Foo {
          foo: string;
        }
        declare const array: string[] | Foo[];
        array.join('');
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseArrayJoin",
				},
			},
		},
		{
			Code: `
        class Foo {
          foo: string;
        }
        declare const tuple: [string, Foo];
        tuple.join('');
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseArrayJoin",
				},
			},
		},
		{
			Code: `
        class Foo {
          foo: string;
        }
        declare const tuple: [Foo, Foo];
        tuple.join('');
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseArrayJoin",
				},
			},
		},
		{
			Code: `
        class Foo {
          foo: string;
        }
        declare const tuple: [Foo | string, string];
        tuple.join('');
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseArrayJoin",
				},
			},
		},
		{
			Code: `
        class Foo {
          foo: string;
        }
        declare const tuple: [string, string] | [Foo, Foo];
        tuple.join('');
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseArrayJoin",
				},
			},
		},
		{
			Code: `
        class Foo {
          foo: string;
        }
        declare const tuple: [Foo, string] & [Foo, Foo];
        tuple.join('');
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseArrayJoin",
				},
			},
		},
		{
			Code: `
        const array = ['string', { foo: 'bar' }];
        array.join('');
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseArrayJoin",
				},
			},
		},
		{
			Code: `
        type Bar = Record<string, string>;
        function foo<T extends string | Bar>(array: T[]) {
          return array.join();
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseArrayJoin",
				},
			},
		},
		{
			Code: `
        String([{}, {}]);
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
        const array = [{}, {}];
        String(array);
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
        class A {
          a: string;
        }
        String([new A(), 'str']);
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
        class Foo {
          foo: string;
        }
        declare const array: (string | Foo)[];
        String(array);
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
        class Foo {
          foo: string;
        }
        declare const array: (string & Foo) | (string | Foo)[];
        String(array);
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
        class Foo {
          foo: string;
        }
        class Bar {
          bar: string;
        }
        declare const array: Foo[] & Bar[];
        String(array);
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
        class Foo {
          foo: string;
        }
        declare const array: string[] | Foo[];
        String(array);
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
        class Foo {
          foo: string;
        }
        declare const tuple: [string, Foo];
        String(tuple);
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
        class Foo {
          foo: string;
        }
        declare const tuple: [Foo, Foo];
        String(tuple);
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
        class Foo {
          foo: string;
        }
        declare const tuple: [Foo | string, string];
        String(tuple);
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
        class Foo {
          foo: string;
        }
        declare const tuple: [string, string] | [Foo, Foo];
        String(tuple);
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
        class Foo {
          foo: string;
        }
        declare const tuple: [Foo, string] & [Foo, Foo];
        String(tuple);
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
        const array = ['string', { foo: 'bar' }];
        String(array);
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
        type Bar = Record<string, string>;
        function foo<T extends string | Bar>(array: T[]) {
          return String(array);
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
        declare const a:
          | {
              [Symbol.toPrimitive](): string;
            }
          | {
              other: true;
            };

        ` + "`${a}`" + `;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
					Line:      10,
					Column:    12,
				},
			},
		},
		{
			Code: `
        declare const a:
          | {
              valueOf(): string;
            }
          | {
              other: true;
            };

        ` + "`${a}`" + `;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
					Line:      10,
					Column:    12,
				},
			},
		},
		{
			Code: `
        [{}, {}].toString();
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
        const array = [{}, {}];
        array.toString();
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
        class A {
          a: string;
        }
        [new A(), 'str'].toString();
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
        class Foo {
          foo: string;
        }
        declare const array: (string | Foo)[];
        array.toString();
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
        class Foo {
          foo: string;
        }
        declare const array: (string & Foo) | (string | Foo)[];
        array.toString();
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
        class Foo {
          foo: string;
        }
        class Bar {
          bar: string;
        }
        declare const array: Foo[] & Bar[];
        array.toString();
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
        class Foo {
          foo: string;
        }
        declare const array: string[] | Foo[];
        array.toString();
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
        class Foo {
          foo: string;
        }
        declare const tuple: [string, Foo];
        tuple.toString();
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
        class Foo {
          foo: string;
        }
        declare const tuple: [Foo, Foo];
        tuple.toString();
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
        class Foo {
          foo: string;
        }
        declare const tuple: [Foo | string, string];
        tuple.toString();
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
        class Foo {
          foo: string;
        }
        declare const tuple: [string, string] | [Foo, Foo];
        tuple.toString();
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
        class Foo {
          foo: string;
        }
        declare const tuple: [Foo, string] & [Foo, Foo];
        tuple.toString();
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
        const array = ['string', { foo: 'bar' }];
        array.toString();
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
        type Bar = Record<string, string>;
        function foo<T extends string | Bar>(array: T[]) {
          return array.toString();
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
        ` + "`" + `${[{}, {}]}` + "`" + `;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
        const array = [{}, {}];
        ` + "`" + `${array}` + "`" + `;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
        class A {
          a: string;
        }
        ` + "`" + `${[new A(), 'str']}` + "`" + `;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
        class Foo {
          foo: string;
        }
        declare const array: (string | Foo)[];
        ` + "`" + `${array}` + "`" + `;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
        class Foo {
          foo: string;
        }
        declare const array: (string & Foo) | (string | Foo)[];
        ` + "`" + `${array}` + "`" + `;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
        class Foo {
          foo: string;
        }
        class Bar {
          bar: string;
        }
        declare const array: Foo[] & Bar[];
        ` + "`" + `${array}` + "`" + `;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
        class Foo {
          foo: string;
        }
        declare const array: string[] | Foo[];
        ` + "`" + `${array}` + "`" + `;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
        class Foo {
          foo: string;
        }
        declare const tuple: [string, Foo];
        ` + "`" + `${tuple}` + "`" + `;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
        class Foo {
          foo: string;
        }
        declare const tuple: [Foo, Foo];
        ` + "`" + `${tuple}` + "`" + `;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
        class Foo {
          foo: string;
        }
        declare const tuple: [Foo | string, string];
        ` + "`" + `${tuple}` + "`" + `;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
        class Foo {
          foo: string;
        }
        declare const tuple: [string, string] | [Foo, Foo];
        ` + "`" + `${tuple}` + "`" + `;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
        class Foo {
          foo: string;
        }
        declare const tuple: [Foo, string] & [Foo, Foo];
        ` + "`" + `${tuple}` + "`" + `;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
        const array = ['string', { foo: 'bar' }];
        ` + "`" + `${array}` + "`" + `;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
        type Bar = Record<string, string>;
        function foo<T extends string | Bar>(array: T[]) {
          return ` + "`" + `${array}` + "`" + `;
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
        type Bar = Record<string, string>;
        function foo<T extends string | Bar>(array: T[]) {
          array[0].toString();
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
        type Bar = Record<string, string>;
        function foo<T extends string | Bar>(value: T) {
          value.toString();
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
type Bar = Record<string, string>;
declare const foo: Bar | string;
foo.toString();
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
        type Bar = Record<string, string>;
        function foo<T extends string | Bar>(array: T[]) {
          return array;
        }
        foo([{ foo: 'foo' }]).join();
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseArrayJoin",
				},
			},
		},
		{
			Code: `
        type Bar = Record<string, string>;
        function foo<T extends string | Bar>(array: T[]) {
          return array;
        }
        foo([{ foo: 'foo' }, 'bar']).join();
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseArrayJoin",
				},
			},
		},
		{
			Code: `
type Value = { foo: string } | Value[];
declare const v: Value;

String(v);
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
type Value = ({ foo: string } | Value)[];
declare const v: Value;

String(v);
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
type Value = [{ foo: string }, Value];
declare const v: Value;

String(v);
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			// Covers the branch where a synthesized mapped-type property has no
			// declarations, so we need to keep checking Object fallbacks.
			Code: `
type Mapped = { [K in 'toString']: () => string };
declare const x: Mapped;
'' + x;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
declare const v: { foo: string }[][];
v.join();
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseArrayJoin",
				},
			},
		},
		// Covers the issue 20733 shape where a recursive tuple-union expression
		// type inside a template literal used to trigger pathological recursion.
		{
			Code: `
type Leaf = { kind: string };

type BinaryExpression = [Leaf | Expression];
type UnaryExpression = [Leaf | Expression];
type UpdateExpression = [Leaf | Expression];
type CallExpression = [Leaf | Expression];
type MemberExpression = [Leaf | Expression];
type OptionalMemberExpression = [Leaf | Expression];
type OptionalCallExpression = [Leaf | Expression];
type AssignmentExpression = [Leaf | Expression];
type ConditionalExpression = [Leaf | Expression];
type SequenceExpression = [Leaf | Expression];
type TSAsExpression = [Leaf | Expression];

type Expression =
  | BinaryExpression
  | UnaryExpression
  | UpdateExpression
  | CallExpression
  | MemberExpression
  | OptionalMemberExpression
  | OptionalCallExpression
  | AssignmentExpression
  | ConditionalExpression
  | SequenceExpression
  | TSAsExpression;

declare const node: Expression;

throw new Error(` + "`" + `Fail: ${node}` + "`" + `);
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
				},
			},
		},
		{
			Code: `
type A = [B, { id: number }];
type B = [A];
declare const a: A;
declare const b: B;
String(a);
String(b);
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
					Line:      6,
				},
				{
					MessageId: "baseToString",
					Line:      7,
				},
			},
		},
		{
			Code: `
type A = [B, { id: number }];
type B = [A];
declare const a: A;
declare const b: B;
String(b);
String(a);
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
					Line:      6,
				},
				{
					MessageId: "baseToString",
					Line:      7,
				},
			},
		},
		{
			Code: `
const obj = { id: 1 };
String(
  (
    obj
  )
);
(
  [obj]
).join();
`,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
					Line:      5,
					Column:    5,
				},
				{
					MessageId: "baseArrayJoin",
					Line:      9,
					Column:    3,
				},
			},
		},
		{
			Code: `
const obj = { id: 1 };
(String)(obj);
(obj.toString)();
([obj].join)();
`,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
					Line:      3,
					Column:    10,
				},
				{
					MessageId: "baseToString",
					Line:      4,
					Column:    2,
				},
				{
					MessageId: "baseArrayJoin",
					Line:      5,
					Column:    2,
				},
			},
		},
		{
			Code: `
type Mixed = [{ id: number }] | ` + tuplesThroughTheirOwnUnions("Mixed") + `;
declare const mixed: Mixed;
String(mixed);
mixed.join();
`,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
					Line:      4,
				},
				{
					MessageId: "baseArrayJoin",
					Line:      5,
				},
			},
		},
		// In a cycle through an intersection the reports depend on which check
		// comes first: the union is "may" before the narrowed check and "will"
		// after it.
		{
			Code: `
type X = ([X] & { a: number }) | { b: number };
declare const x: X;
String(x);
if ('a' in x) {
  String(x);
}
`,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
					Line:      4,
				},
				{
					MessageId: "baseToString",
					Line:      6,
				},
			},
		},
		{
			Code: `
type X = ([X] & { a: number }) | { b: number };
declare const x: X;
if ('a' in x) {
  String(x);
}
String(x);
`,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "baseToString",
					Line:      5,
				},
				{
					MessageId: "baseToString",
					Line:      7,
				},
			},
		},
	})
}
