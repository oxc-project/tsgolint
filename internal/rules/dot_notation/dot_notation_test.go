package dot_notation

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestDotNotation(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.minimal.json", t, &DotNotationRule, []rule_tester.ValidTestCase{
		{Code: "a.b;"},
		{Code: "a.b.c;"},
		{Code: "a['12'];"},
		{Code: "a[b];"},
		{Code: "a[0];"},
		{Code: "a.b.c;", Options: rule_tester.OptionsFromJSON[DotNotationOptions]("{\"allowKeywords\":false}")},
		{Code: "a.arguments;", Options: rule_tester.OptionsFromJSON[DotNotationOptions]("{\"allowKeywords\":false}")},
		{Code: "a.let;", Options: rule_tester.OptionsFromJSON[DotNotationOptions]("{\"allowKeywords\":false}")},
		{Code: "a.yield;", Options: rule_tester.OptionsFromJSON[DotNotationOptions]("{\"allowKeywords\":false}")},
		{Code: "a.eval;", Options: rule_tester.OptionsFromJSON[DotNotationOptions]("{\"allowKeywords\":false}")},
		{Code: "a[0];", Options: rule_tester.OptionsFromJSON[DotNotationOptions]("{\"allowKeywords\":false}")},
		{Code: "a['while'];", Options: rule_tester.OptionsFromJSON[DotNotationOptions]("{\"allowKeywords\":false}")},
		{Code: "a['true'];", Options: rule_tester.OptionsFromJSON[DotNotationOptions]("{\"allowKeywords\":false}")},
		{Code: "a['null'];", Options: rule_tester.OptionsFromJSON[DotNotationOptions]("{\"allowKeywords\":false}")},
		{Code: "a[true];", Options: rule_tester.OptionsFromJSON[DotNotationOptions]("{\"allowKeywords\":false}")},
		{Code: "a[null];", Options: rule_tester.OptionsFromJSON[DotNotationOptions]("{\"allowKeywords\":false}")},
		{Code: "a.true;", Options: rule_tester.OptionsFromJSON[DotNotationOptions]("{\"allowKeywords\":true}")},
		{Code: "a.null;", Options: rule_tester.OptionsFromJSON[DotNotationOptions]("{\"allowKeywords\":true}")},
		{Code: "a['snake_case'];", Options: rule_tester.OptionsFromJSON[DotNotationOptions]("{\"allowPattern\":\"^[a-z]+(_[a-z]+)+$\"}")},
		{Code: "a['lots_of_snake_case'];", Options: rule_tester.OptionsFromJSON[DotNotationOptions]("{\"allowPattern\":\"^[a-z]+(_[a-z]+)+$\"}")},
		{Code: "a[`time${range}`];"},
		{Code: "a[`while`];", Options: rule_tester.OptionsFromJSON[DotNotationOptions]("{\"allowKeywords\":false}")},
		{Code: "a[`time range`];"},
		{Code: "a.true;"},
		{Code: "a.null;"},
		{Code: "a[undefined];"},
		{Code: "a[void 0];"},
		{Code: "a[b()];"},
		{Code: "a[/(?<zero>0)/];"},
		{Code: "\nclass X {\n  private priv_prop = 123;\n}\n\nconst x = new X();\nx['priv_prop'] = 123;\n      ", Options: rule_tester.OptionsFromJSON[DotNotationOptions]("{\"allowPrivateClassPropertyAccess\":true}")},
		{Code: "\nclass X {\n  protected protected_prop = 123;\n}\n\nconst x = new X();\nx['protected_prop'] = 123;\n      ", Options: rule_tester.OptionsFromJSON[DotNotationOptions]("{\"allowProtectedClassPropertyAccess\":true}")},
		{Code: "\nclass X {\n  prop: string;\n  [key: string]: number;\n}\n\nconst x = new X();\nx['hello'] = 3;\n      ", Options: rule_tester.OptionsFromJSON[DotNotationOptions]("{\"allowIndexSignaturePropertyAccess\":true}")},
		{Code: "\ninterface Nested {\n  property: string;\n  [key: string]: number | string;\n}\n\nclass Dingus {\n  nested: Nested;\n}\n\nlet dingus: Dingus | undefined;\n\ndingus?.nested.property;\ndingus?.nested['hello'];\n      ", Options: rule_tester.OptionsFromJSON[DotNotationOptions]("{\"allowIndexSignaturePropertyAccess\":true}")},
		{Code: "\nclass X {\n  private priv_prop = 123;\n}\n\nlet x: X | undefined;\nconsole.log(x?.['priv_prop']);\n      ", Options: rule_tester.OptionsFromJSON[DotNotationOptions]("{\"allowPrivateClassPropertyAccess\":true}")},
		{Code: "\nclass X {\n  protected priv_prop = 123;\n}\n\nlet x: X | undefined;\nconsole.log(x?.['priv_prop']);\n      ", Options: rule_tester.OptionsFromJSON[DotNotationOptions]("{\"allowProtectedClassPropertyAccess\":true}")},
		{Code: "\ntype Foo = {\n  bar: boolean;\n  [key: `key_${string}`]: number;\n};\ndeclare const foo: Foo;\nfoo['key_baz'];\n      ", TSConfig: "tsconfig.noPropertyAccessFromIndexSignature.json"},
		{Code: "\ntype Key = Lowercase<string>;\ntype Foo = {\n  BAR: boolean;\n  [key: Lowercase<string>]: number;\n};\ndeclare const foo: Foo;\nfoo['bar'];\n      ", TSConfig: "tsconfig.noPropertyAccessFromIndexSignature.json"},
		{Code: "\ntype ExtraKey = `extra${string}`;\n\ntype Foo = {\n  foo: string;\n  [extraKey: ExtraKey]: number;\n};\n\nfunction f<T extends Foo>(x: T) {\n  x['extraKey'];\n}\n      ", TSConfig: "tsconfig.noPropertyAccessFromIndexSignature.json"},
		{Code: "\ntype Foo = {\n  [key: string]: number;\n};\ndeclare const foo: Foo;\nfoo[`key_baz`];\n      ", TSConfig: "tsconfig.noPropertyAccessFromIndexSignature.json"},
		{Code: "a['X-Amzn-Trace-Id'];"},
		{Code: "a['X-Amzn-Trace-Id'];", Tsx: true},
		{Code: "a['Prénom'];"},
		{Code: "a['π'];"},
		{Code: "a['has space'];"},
		// https://github.com/oxc-project/tsgolint/issues/1027
		// A write goes through the (non-public) setter, so visibility must be
		// evaluated from the setter and not the paired public getter.
		{
			Code:    "\nclass Example {\n  private _a = 0;\n  public get prot(): number {\n    return this._a;\n  }\n  protected set prot(v: number) {\n    this._a = v;\n  }\n}\n\ndeclare const obj: Example;\n\nobj['prot'] = 1;",
			Options: rule_tester.OptionsFromJSON[DotNotationOptions]("{\"allowProtectedClassPropertyAccess\":true}"),
		},
		{
			Code:    "\nclass Example {\n  private _b = 0;\n  public get priv(): number {\n    return this._b;\n  }\n  private set priv(v: number) {\n    this._b = v;\n  }\n}\n\ndeclare const obj: Example;\n\nobj['priv'] = 1;",
			Options: rule_tester.OptionsFromJSON[DotNotationOptions]("{\"allowPrivateClassPropertyAccess\":true}"),
		},
		{
			Code:    "\nclass Example {\n  private _a = 0;\n  public get prot(): number {\n    return this._a;\n  }\n  protected set prot(v: number) {\n    this._a = v;\n  }\n\n  private _b = 0;\n  public get priv(): number {\n    return this._b;\n  }\n  private set priv(v: number) {\n    this._b = v;\n  }\n}\n\ndeclare const obj: Example;\n\nobj['prot'] = 1;\nobj['priv'] = 1;",
			Options: rule_tester.OptionsFromJSON[DotNotationOptions]("{\"allowPrivateClassPropertyAccess\":true,\"allowProtectedClassPropertyAccess\":true}"),
		},
		{
			Code:    "\nclass X {\n  private priv_prop = 123;\n}\n\nconst x = new X();\nx[('priv_prop')] = 123;\n      ",
			Options: rule_tester.OptionsFromJSON[DotNotationOptions]("{\"allowPrivateClassPropertyAccess\":true}"),
		},
		{
			Code:    "\ndeclare const dict: { [k: `key_${string}`]: number };\ndict['key_item'];\n      ",
			Options: rule_tester.OptionsFromJSON[DotNotationOptions]("{\"allowIndexSignaturePropertyAccess\":true}"),
		},
		// https://github.com/oxc-project/tsrs/issues/1254
		// `x.a` is TS4111 whenever an index signature applies to "a", including
		// key types that are intersections such as type-fest's `LiteralUnion`.
		{
			Code:     "\ndeclare const plain: Record<string, number>;\nplain['a'];\n      ",
			TSConfig: "tsconfig.noPropertyAccessFromIndexSignature.json",
		},
		{
			Code:     "\ndeclare const intersection: Record<string & {}, number>;\nintersection['a'];\n      ",
			TSConfig: "tsconfig.noPropertyAccessFromIndexSignature.json",
		},
		{
			Code:     "\ndeclare const literalUnion: Record<'known' | (string & {}), number>;\nliteralUnion['a'];\n      ",
			TSConfig: "tsconfig.noPropertyAccessFromIndexSignature.json",
		},
		{
			Code:    "\ndeclare const intersection: Record<string & {}, number>;\nintersection['a'];\n      ",
			Options: rule_tester.OptionsFromJSON[DotNotationOptions]("{\"allowIndexSignaturePropertyAccess\":true}"),
		},
		{
			Code:     "\ndeclare const union: Record<string & {}, number> | Record<'known' | (string & {}), boolean>;\nunion['a'];\n      ",
			TSConfig: "tsconfig.noPropertyAccessFromIndexSignature.json",
		},
		{
			Code:     "\ndeclare const both: { known: number } & Record<string & {}, number>;\nboth['a'];\n      ",
			TSConfig: "tsconfig.noPropertyAccessFromIndexSignature.json",
		},
	}, []rule_tester.InvalidTestCase{
		{
			Code:    "\nclass X {\n  private priv_prop = 123;\n}\n\nconst x = new X();\nx['priv_prop'] = 123;\n      ",
			Options: rule_tester.OptionsFromJSON[DotNotationOptions]("{\"allowPrivateClassPropertyAccess\":false}"),
			Output:  []string{"\nclass X {\n  private priv_prop = 123;\n}\n\nconst x = new X();\nx.priv_prop = 123;\n      "},
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "useDot"},
			},
		},
		{
			Code:   "\nclass X {\n  public pub_prop = 123;\n}\n\nconst x = new X();\nx['pub_prop'] = 123;\n      ",
			Output: []string{"\nclass X {\n  public pub_prop = 123;\n}\n\nconst x = new X();\nx.pub_prop = 123;\n      "},
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "useDot"},
			},
		},
		{
			Code:   "a['true'];",
			Output: []string{"a.true;"},
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "useDot"},
			},
		},
		{
			Code:   "a['time'];",
			Output: []string{"a.time;"},
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "useDot"},
			},
		},
		{
			Code:   "a[null];",
			Output: []string{"a.null;"},
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "useDot"},
			},
		},
		{
			Code:   "a[true];",
			Output: []string{"a.true;"},
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "useDot"},
			},
		},
		{
			Code:   "a[false];",
			Output: []string{"a.false;"},
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "useDot"},
			},
		},
		{
			Code:   "a['b'];",
			Output: []string{"a.b;"},
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "useDot"},
			},
		},
		{
			Code:   "a.b['c'];",
			Output: []string{"a.b.c;"},
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "useDot"},
			},
		},
		{
			Code:    "a['_dangle'];",
			Options: rule_tester.OptionsFromJSON[DotNotationOptions]("{\"allowPattern\":\"^[a-z]+(_[a-z]+)+$\"}"),
			Output:  []string{"a._dangle;"},
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "useDot"},
			},
		},
		{
			Code:    "a['SHOUT_CASE'];",
			Options: rule_tester.OptionsFromJSON[DotNotationOptions]("{\"allowPattern\":\"^[a-z]+(_[a-z]+)+$\"}"),
			Output:  []string{"a.SHOUT_CASE;"},
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "useDot"},
			},
		},
		{
			Code:   "\na\n  ['SHOUT_CASE'];\n      ",
			Output: []string{"\na\n  .SHOUT_CASE;\n      "},
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "useDot", Line: 3, Column: 4},
			},
		},
		{
			Code:   "getResource()\n    .then(function(){})\n    [\"catch\"](function(){})\n    .then(function(){})\n    [\"catch\"](function(){});",
			Output: []string{"getResource()\n    .then(function(){})\n    .catch(function(){})\n    .then(function(){})\n    .catch(function(){});"},
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "useDot", Line: 3, Column: 6},
				{MessageId: "useDot", Line: 5, Column: 6},
			},
		},
		{
			Code:    "\nfoo\n  .while;\n      ",
			Options: rule_tester.OptionsFromJSON[DotNotationOptions]("{\"allowKeywords\":false}"),
			Output:  []string{"\nfoo\n  [\"while\"];\n      "},
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "useBrackets"},
			},
		},
		{
			Code:   "foo[/* comment */ 'bar'];",
			Output: []string{"foo.bar;"},
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "useDot"},
			},
		},
		{
			Code:   "foo['bar' /* comment */];",
			Output: []string{"foo.bar;"},
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "useDot"},
			},
		},
		{
			Code:   "foo['bar'];",
			Output: []string{"foo.bar;"},
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "useDot"},
			},
		},
		{
			Code:    "foo./* comment */ while;",
			Options: rule_tester.OptionsFromJSON[DotNotationOptions]("{\"allowKeywords\":false}"),
			Output:  []string{"foo/* comment */ [\"while\"];"},
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "useBrackets"},
			},
		},
		{
			Code:   "foo[null];",
			Output: []string{"foo.null;"},
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "useDot"},
			},
		},
		{
			Code:   "foo['bar'] instanceof baz;",
			Output: []string{"foo.bar instanceof baz;"},
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "useDot"},
			},
		},
		{
			Code:    "let.if();",
			Options: rule_tester.OptionsFromJSON[DotNotationOptions]("{\"allowKeywords\":false}"),
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "useBrackets"},
			},
		},
		{
			Code:    "\nclass X {\n  protected protected_prop = 123;\n}\n\nconst x = new X();\nx['protected_prop'] = 123;\n      ",
			Options: rule_tester.OptionsFromJSON[DotNotationOptions]("{\"allowProtectedClassPropertyAccess\":false}"),
			Output:  []string{"\nclass X {\n  protected protected_prop = 123;\n}\n\nconst x = new X();\nx.protected_prop = 123;\n      "},
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "useDot"},
			},
		},
		{
			Code:    "\nclass X {\n  prop: string;\n  [key: string]: number;\n}\n\nconst x = new X();\nx['prop'] = 'hello';\n      ",
			Options: rule_tester.OptionsFromJSON[DotNotationOptions]("{\"allowIndexSignaturePropertyAccess\":true}"),
			Output:  []string{"\nclass X {\n  prop: string;\n  [key: string]: number;\n}\n\nconst x = new X();\nx.prop = 'hello';\n      "},
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "useDot"},
			},
		},
		{
			Code:   "\ntype Foo = {\n  bar: boolean;\n  [key: `key_${string}`]: number;\n};\nfoo['key_baz'];\n      ",
			Output: []string{"\ntype Foo = {\n  bar: boolean;\n  [key: `key_${string}`]: number;\n};\nfoo.key_baz;\n      "},
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "useDot"},
			},
		},
		{
			Code:   "\ntype ExtraKey = `extra${string}`;\n\ntype Foo = {\n  foo: string;\n  [extraKey: ExtraKey]: number;\n};\n\nfunction f<T extends Foo>(x: T) {\n  x['extraKey'];\n}\n      ",
			Output: []string{"\ntype ExtraKey = `extra${string}`;\n\ntype Foo = {\n  foo: string;\n  [extraKey: ExtraKey]: number;\n};\n\nfunction f<T extends Foo>(x: T) {\n  x.extraKey;\n}\n      "},
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "useDot"},
			},
		},
		{
			Code:   "\ntype Foo = {\n  prop: boolean;\n  [key: string]: number | boolean;\n};\ndeclare const foo: Foo;\nfoo[`prop`];\n      ",
			Output: []string{"\ntype Foo = {\n  prop: boolean;\n  [key: string]: number | boolean;\n};\ndeclare const foo: Foo;\nfoo.prop;\n      "},
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "useDot"},
			},
			TSConfig: "tsconfig.noPropertyAccessFromIndexSignature.json",
		},
		{
			Code:   "foo?.['bar'];",
			Output: []string{"foo?.bar;"},
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "useDot"},
			},
		},
		// https://github.com/oxc-project/tsgolint/issues/1027
		// A read goes through the public getter, so it must still be reported
		// even when the paired setter is protected and the option is enabled.
		{
			Code:    "\nclass Example {\n  private _a = 0;\n  public get prot(): number {\n    return this._a;\n  }\n  protected set prot(v: number) {\n    this._a = v;\n  }\n}\n\ndeclare const obj: Example;\n\nobj['prot'];",
			Options: rule_tester.OptionsFromJSON[DotNotationOptions]("{\"allowProtectedClassPropertyAccess\":true}"),
			Output:  []string{"\nclass Example {\n  private _a = 0;\n  public get prot(): number {\n    return this._a;\n  }\n  protected set prot(v: number) {\n    this._a = v;\n  }\n}\n\ndeclare const obj: Example;\n\nobj.prot;"},
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "useDot"},
			},
		},
		{
			Code:   "const obj = { name: 'ok' };\nobj[((\"name\"))];\nobj[(`name`)];",
			Output: []string{"const obj = { name: 'ok' };\nobj.name;\nobj.name;"},
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "useDot", Line: 2, Column: 7},
				{MessageId: "useDot", Line: 3, Column: 6},
			},
		},
		{
			Code:   "\ndeclare const target: any;\ntarget['name'];\n      ",
			Output: []string{"\ndeclare const target: any;\ntarget.name;\n      "},
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "useDot"},
			},
			TSConfig: "tsconfig.noPropertyAccessFromIndexSignature.json",
		},
		// A declared property is not an index signature access, even when the
		// object also has an index signature with an intersection key type.
		{
			Code:   "\ndeclare const literalUnion: Record<'known' | (string & {}), number>;\nliteralUnion['known'];\n      ",
			Output: []string{"\ndeclare const literalUnion: Record<'known' | (string & {}), number>;\nliteralUnion.known;\n      "},
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "useDot"},
			},
			TSConfig: "tsconfig.noPropertyAccessFromIndexSignature.json",
		},
		{
			Code:   "\ndeclare const both: { known: number } & Record<string & {}, number>;\nboth['known'];\n      ",
			Output: []string{"\ndeclare const both: { known: number } & Record<string & {}, number>;\nboth.known;\n      "},
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "useDot"},
			},
			TSConfig: "tsconfig.noPropertyAccessFromIndexSignature.json",
		},
		// No index signature applies to "a" here ("a" is not assignable to the
		// key type), so `x.a` is not TS4111 and the access is reported.
		{
			Code:   "\ndeclare const branded: Record<string & { __brand: 'x' }, number>;\nbranded['a'];\n      ",
			Output: []string{"\ndeclare const branded: Record<string & { __brand: 'x' }, number>;\nbranded.a;\n      "},
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "useDot"},
			},
			TSConfig: "tsconfig.noPropertyAccessFromIndexSignature.json",
		},
		{
			Code:    "\ndeclare const dict: { [k: `key_${string}`]: number };\ndict['other'];\n      ",
			Output:  []string{"\ndeclare const dict: { [k: `key_${string}`]: number };\ndict.other;\n      "},
			Options: rule_tester.OptionsFromJSON[DotNotationOptions]("{\"allowIndexSignaturePropertyAccess\":true}"),
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "useDot"},
			},
		},
	})
}
