package no_unnecessary_type_conversion

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestNoUnnecessaryTypeConversion(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.minimal.json", t, &NoUnnecessaryTypeConversionRule, []rule_tester.ValidTestCase{
		{Code: "String(1);"},
		{Code: "(1).toString();"},
		{Code: "`${1}`;"},
		{Code: "'' + 1;"},
		{Code: "1 + '';"},
		{Code: "\n      let str = 1;\n      str += '';\n    "},
		{Code: "const obj = { prop: 'asdf' }; obj.prop += '';"},
		{Code: "const arr = ['asdf']; arr[0] += '';"},
		{Code: "Number('2');"},
		{Code: "+'2';"},
		{Code: "~~'2';"},
		{Code: "~~1.1;"},
		{Code: "~~-1.1;"},
		{Code: "~~(1.5 + 2.3);"},
		{Code: "~~(1 / 3);"},
		{Code: "Boolean(0);"},
		{Code: "!!0;"},
		{Code: "BigInt(3);"},
		{Code: "new String('asdf');"},
		{Code: "new Number(2);"},
		{Code: "new Boolean(true);"},
		{Code: "!false;"},
		{Code: "~2;"},
		{Code: "\n      function String(value: unknown) {\n        return value;\n      }\n      String('asdf');\n      export {};\n    "},
		{Code: "\n      function Number(value: unknown) {\n        return value;\n      }\n      Number(2);\n      export {};\n    "},
		{Code: "\n      function Boolean(value: unknown) {\n        return value;\n      }\n      Boolean(true);\n      export {};\n    "},
		{Code: "\n      function BigInt(value: unknown) {\n        return value;\n      }\n      BigInt(3n);\n      export {};\n    "},
		{Code: "\n      function String(value: unknown) {\n        return value;\n      }\n      function foo(value: string) {\n        return String(value);\n      }\n      export {};\n    "},
		{Code: "\n      function Number(value: unknown) {\n        return value;\n      }\n      function foo(value: number) {\n        return Number(value);\n      }\n      export {};\n    "},
		{Code: "\n      function Boolean(value: unknown) {\n        return value;\n      }\n      function foo(value: boolean) {\n        return Boolean(value);\n      }\n      export {};\n    "},
		{Code: "\n      function BigInt(value: unknown) {\n        return value;\n      }\n      function foo(value: bigint) {\n        return BigInt(value);\n      }\n      export {};\n    "},
		{Code: "\n      function toString(value: unknown) {\n        return value;\n      }\n      toString('asdf');\n    "},
		{Code: "\n      export {};\n      declare const toString: string;\n      toString.toUpperCase();\n    "},
		{Code: "String(...(['asdf'] as [string]));"},
		{Code: "String('asdf', console.log('extra'));"},
		{Code: "'asdf'.toString(console.log('extra'));"},
		{Code: "String(new String());"},
		{Code: "new String().toString();"},
		{Code: "'' + new String();"},
		{Code: "new String() + '';"},
		{Code: "\n      let str = new String();\n      str += '';\n    "},
		{Code: "Number(new Number());"},
		{Code: "+new Number();"},
		{Code: "~~new Number();"},
		{Code: "Boolean(new Boolean());"},
		{Code: "!!new Boolean();"},
		{Code: "\n      enum CustomIds {\n        Id1 = 'id1',\n        Id2 = 'id2',\n      }\n      const customId = 'id1';\n      const compareWithToString = customId === CustomIds.Id1.toString();\n    "},
		{Code: "function wrap(String: StringConstructor) { return String('x'); }"},
		{Code: "function wrap() { const Number = globalThis.Number; return Number(1); }"},
		{Code: "function f<T extends string>(x: T) { return x + ''; }"},
		{Code: "function f<T extends string>(x: T) { return '' + x; }"},
		{Code: "function f<T extends string>(x: T) {\nx += '';\nreturn x;\n}\n"},
		{Code: "function f<T extends number>(x: T) { return +x; }"},
		{Code: "function f<T extends boolean>(x: T) { return !!x; }"},
		{Code: "function f<T extends 3 | 4>(x: T) { return ~~x; }"},
		{Code: "~~2147483648;"},
		{Code: "~~(-2147483649);"},
		{Code: "~~-2147483649;"},
		{Code: "~~3000000000;"},
		{Code: "~~9007199254740991;"},
		{Code: "~~Infinity;"},
		{Code: "~~(-Infinity);"},
		{Code: "~~NaN;"},
		{Code: "declare const x: 3 | 3000000000;\n~~x;"},
		{Code: "declare const x: 1e10;\n~~x;"},
		{Code: "const enum E { Big = 2147483648 }\n~~E.Big;"},
		{Code: "const enum E { NegBig = -2147483649 }\n~~E.NegBig;"},
		{Code: "enum E { Inf = 1 / 0 }\n~~E.Inf;"},
		{Code: "enum E { Nan = 0 / 0 }\n~~E.Nan;"},
		{Code: "const s = 'a';\nnew (String as any)(s);"},
	}, []rule_tester.InvalidTestCase{
		{
			Code: "String('asdf');",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Column:    1,
					EndColumn: 7,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "'asdf';",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "'asdf' satisfies string;",
						},
					},
				},
			},
		},
		{
			Code: "'asdf'.toString();",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Column:    8,
					EndColumn: 18,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "'asdf';",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "'asdf' satisfies string;",
						},
					},
				},
			},
		},
		{
			Code: "'' + 'asdf';",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Column:    1,
					EndColumn: 6,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "'asdf';",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "'asdf' satisfies string;",
						},
					},
				},
			},
		},
		{
			Code: "'asdf' + '';",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Column:    7,
					EndColumn: 12,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "'asdf';",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "'asdf' satisfies string;",
						},
					},
				},
			},
		},
		{
			Code: "\nlet str = 'asdf';\nstr += '';\n      ",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      3,
					Column:    1,
					EndLine:   3,
					EndColumn: 10,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "\nlet str = 'asdf';\n\n      ",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "\nlet str = 'asdf';\nstr satisfies string;\n      ",
						},
					},
				},
			},
		},
		{
			Code: "\nlet str = 'asdf';\n'asdf' + (str += '');\n      ",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      3,
					Column:    11,
					EndLine:   3,
					EndColumn: 20,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "\nlet str = 'asdf';\n'asdf' + (str);\n      ",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "\nlet str = 'asdf';\n'asdf' + (str satisfies string);\n      ",
						},
					},
				},
			},
		},
		{
			Code: "Number(123);",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Column:    1,
					EndColumn: 7,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "123;",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "123 satisfies number;",
						},
					},
				},
			},
		},
		{
			Code: "+123;",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Column:    1,
					EndColumn: 2,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "123;",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "123 satisfies number;",
						},
					},
				},
			},
		},
		{
			Code: "~~123;",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Column:    1,
					EndColumn: 3,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "123;",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "123 satisfies number;",
						},
					},
				},
			},
		},
		{
			Code: "Boolean(true);",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Column:    1,
					EndColumn: 8,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "true;",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "true satisfies boolean;",
						},
					},
				},
			},
		},
		{
			Code: "!!true;",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Column:    1,
					EndColumn: 3,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "true;",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "true satisfies boolean;",
						},
					},
				},
			},
		},
		{
			Code: "BigInt(3n);",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Column:    1,
					EndColumn: 7,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "3n;",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "3n satisfies bigint;",
						},
					},
				},
			},
		},
		{
			Code: "\n        function f<T extends string>(x: T) {\n          return String(x);\n        }\n      ",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      3,
					Column:    18,
					EndLine:   3,
					EndColumn: 24,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "\n        function f<T extends string>(x: T) {\n          return x;\n        }\n      ",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "\n        function f<T extends string>(x: T) {\n          return x satisfies string;\n        }\n      ",
						},
					},
				},
			},
		},
		{
			Code: "\n        function f<T extends number>(x: T) {\n          return Number(x);\n        }\n      ",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      3,
					Column:    18,
					EndLine:   3,
					EndColumn: 24,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "\n        function f<T extends number>(x: T) {\n          return x;\n        }\n      ",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "\n        function f<T extends number>(x: T) {\n          return x satisfies number;\n        }\n      ",
						},
					},
				},
			},
		},
		{
			Code: "\n        function f<T extends boolean>(x: T) {\n          return Boolean(x);\n        }\n      ",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      3,
					Column:    18,
					EndLine:   3,
					EndColumn: 25,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "\n        function f<T extends boolean>(x: T) {\n          return x;\n        }\n      ",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "\n        function f<T extends boolean>(x: T) {\n          return x satisfies boolean;\n        }\n      ",
						},
					},
				},
			},
		},
		{
			Code: "\n        function f<T extends bigint>(x: T) {\n          return BigInt(x);\n        }\n      ",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      3,
					Column:    18,
					EndLine:   3,
					EndColumn: 24,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "\n        function f<T extends bigint>(x: T) {\n          return x;\n        }\n      ",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "\n        function f<T extends bigint>(x: T) {\n          return x satisfies bigint;\n        }\n      ",
						},
					},
				},
			},
		},
		{
			Code: "String('a' + 'b').length;",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Column:    1,
					EndColumn: 7,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "('a' + 'b').length;",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "(('a' + 'b') satisfies string).length;",
						},
					},
				},
			},
		},
		{
			Code: "('a' + 'b').toString().length;",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Column:    13,
					EndColumn: 23,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "('a' + 'b').length;",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "(('a' + 'b') satisfies string).length;",
						},
					},
				},
			},
		},
		{
			Code: "2 * +(2 + 2);",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Column:    5,
					EndColumn: 6,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "2 * (2 + 2);",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "2 * ((2 + 2) satisfies number);",
						},
					},
				},
			},
		},
		{
			Code: "2 * Number(2 + 2);",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Column:    5,
					EndColumn: 11,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "2 * (2 + 2);",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "2 * ((2 + 2) satisfies number);",
						},
					},
				},
			},
		},
		{
			Code: "false && !!(false || true);",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Column:    10,
					EndColumn: 12,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "false && (false || true);",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "false && ((false || true) satisfies boolean);",
						},
					},
				},
			},
		},
		{
			Code: "false && Boolean(false || true);",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Column:    10,
					EndColumn: 17,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "false && (false || true);",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "false && ((false || true) satisfies boolean);",
						},
					},
				},
			},
		},
		{
			Code: "2n * BigInt(2n + 2n);",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Column:    6,
					EndColumn: 12,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "2n * (2n + 2n);",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "2n * ((2n + 2n) satisfies bigint);",
						},
					},
				},
			},
		},
		{
			Code: "\n        let str = 'asdf';\n        String(str).length;\n      ",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      3,
					Column:    9,
					EndLine:   3,
					EndColumn: 15,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "\n        let str = 'asdf';\n        str.length;\n      ",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "\n        let str = 'asdf';\n        (str satisfies string).length;\n      ",
						},
					},
				},
			},
		},
		{
			Code: "\n        let str = 'asdf';\n        str.toString().length;\n      ",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Column:    13,
					EndColumn: 23,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "\n        let str = 'asdf';\n        str.length;\n      ",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "\n        let str = 'asdf';\n        (str satisfies string).length;\n      ",
						},
					},
				},
			},
		},
		{
			Code: "~~1;",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Column:    1,
					EndColumn: 3,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "1;",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "1 satisfies number;",
						},
					},
				},
			},
		},
		{
			Code: "~~-1;",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Column:    1,
					EndColumn: 3,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "(-1);",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "(-1) satisfies number;",
						},
					},
				},
			},
		},
		{
			Code: "\n        declare const threeOrFour: 3 | 4;\n        ~~threeOrFour;\n      ",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      3,
					Column:    9,
					EndColumn: 11,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "\n        declare const threeOrFour: 3 | 4;\n        threeOrFour;\n      ",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "\n        declare const threeOrFour: 3 | 4;\n        threeOrFour satisfies number;\n      ",
						},
					},
				},
			},
		},
		{
			Code: "declare const value: string;\nconst result = (\n  value\n) + '';",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      3,
					Column:    8,
					EndLine:   4,
					EndColumn: 7,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "declare const value: string;\nconst result = value;",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "declare const value: string;\nconst result = value satisfies string;",
						},
					},
				},
			},
		},
		{
			Code: "((Number))(1);",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      1,
					Column:    3,
					EndColumn: 9,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "1;",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "1 satisfies number;",
						},
					},
				},
			},
		},
		{
			Code: "!(!true);",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      1,
					Column:    1,
					EndColumn: 4,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "true;",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "true satisfies boolean;",
						},
					},
				},
			},
		},
		{
			Code: "~(~1);",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      1,
					Column:    1,
					EndColumn: 4,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "1;",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "1 satisfies number;",
						},
					},
				},
			},
		},
		{
			Code: "'x' + ('');",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      1,
					Column:    4,
					EndColumn: 11,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "'x';",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "'x' satisfies string;",
						},
					},
				},
			},
		},
		{
			Code: "declare const s: string;\ns.\n  toString();",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      3,
					Column:    3,
					EndLine:   3,
					EndColumn: 13,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "declare const s: string;\ns;",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "declare const s: string;\ns satisfies string;",
						},
					},
				},
			},
		},
		{
			Code: "~~2147483647;",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      1,
					Column:    1,
					EndColumn: 3,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "2147483647;",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "2147483647 satisfies number;",
						},
					},
				},
			},
		},
		{
			Code: "~~(-2147483648);",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      1,
					Column:    1,
					EndColumn: 3,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "(-2147483648);",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "(-2147483648) satisfies number;",
						},
					},
				},
			},
		},
		{
			Code: "~~-2147483648;",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      1,
					Column:    1,
					EndColumn: 3,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "(-2147483648);",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "(-2147483648) satisfies number;",
						},
					},
				},
			},
		},
		{
			Code: "declare const x: -2147483648 | 2147483647;\n~~x;",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      2,
					Column:    1,
					EndColumn: 3,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "declare const x: -2147483648 | 2147483647;\nx;",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "declare const x: -2147483648 | 2147483647;\nx satisfies number;",
						},
					},
				},
			},
		},
		{
			Code: "let s = 'a';\ndeclare const cond: boolean;\nif (cond) s += '';",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      3,
					Column:    11,
					EndLine:   3,
					EndColumn: 18,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "let s = 'a';\ndeclare const cond: boolean;\nif (cond) {}",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "let s = 'a';\ndeclare const cond: boolean;\nif (cond) s satisfies string;",
						},
					},
				},
			},
		},
		{
			Code: "let s = 'a';\ndeclare const cond: boolean;\ndeclare function use(x: string): void;\nif (cond) s += ''; else use(s);",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      4,
					Column:    11,
					EndLine:   4,
					EndColumn: 18,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "let s = 'a';\ndeclare const cond: boolean;\ndeclare function use(x: string): void;\nif (cond) {} else use(s);",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "let s = 'a';\ndeclare const cond: boolean;\ndeclare function use(x: string): void;\nif (cond) s satisfies string; else use(s);",
						},
					},
				},
			},
		},
		{
			Code: "let s = 'a';\ndeclare const cond: boolean;\ndeclare function use(x: string): void;\nif (cond) use(s); else s += '';",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      4,
					Column:    24,
					EndLine:   4,
					EndColumn: 31,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "let s = 'a';\ndeclare const cond: boolean;\ndeclare function use(x: string): void;\nif (cond) use(s); else {}",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "let s = 'a';\ndeclare const cond: boolean;\ndeclare function use(x: string): void;\nif (cond) use(s); else s satisfies string;",
						},
					},
				},
			},
		},
		{
			Code: "let s = 'a';\ndeclare const cond: boolean;\nwhile (cond) s += '';",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      3,
					Column:    14,
					EndLine:   3,
					EndColumn: 21,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "let s = 'a';\ndeclare const cond: boolean;\nwhile (cond) {}",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "let s = 'a';\ndeclare const cond: boolean;\nwhile (cond) s satisfies string;",
						},
					},
				},
			},
		},
		{
			Code: "let s = 'a';\ndeclare const cond: boolean;\ndo s += ''; while (cond);",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      3,
					Column:    4,
					EndLine:   3,
					EndColumn: 11,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "let s = 'a';\ndeclare const cond: boolean;\ndo {} while (cond);",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "let s = 'a';\ndeclare const cond: boolean;\ndo s satisfies string; while (cond);",
						},
					},
				},
			},
		},
		{
			Code: "let s = 'a';\nfor (let i = 0; i < 1; i++) s += '';",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      2,
					Column:    29,
					EndLine:   2,
					EndColumn: 36,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "let s = 'a';\nfor (let i = 0; i < 1; i++) {}",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "let s = 'a';\nfor (let i = 0; i < 1; i++) s satisfies string;",
						},
					},
				},
			},
		},
		{
			Code: "let s = 'a';\nlabel: s += '';",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      2,
					Column:    8,
					EndLine:   2,
					EndColumn: 15,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "let s = 'a';\nlabel: {}",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "let s = 'a';\nlabel: s satisfies string;",
						},
					},
				},
			},
		},
		{
			Code: "let s = 'a';\ndeclare const cond: boolean;\nif (cond) { s += ''; }",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      3,
					Column:    13,
					EndLine:   3,
					EndColumn: 20,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "let s = 'a';\ndeclare const cond: boolean;\nif (cond) {  }",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "let s = 'a';\ndeclare const cond: boolean;\nif (cond) { s satisfies string; }",
						},
					},
				},
			},
		},
		{
			Code: "let s = 'a';\nswitch (s) { case 'a': s += ''; break; }",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      2,
					Column:    24,
					EndLine:   2,
					EndColumn: 31,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "let s = 'a';\nswitch (s) { case 'a':  break; }",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "let s = 'a';\nswitch (s) { case 'a': s satisfies string; break; }",
						},
					},
				},
			},
		},
		{
			Code: "const s = 'a';\nconst r = String(s)!;",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      2,
					Column:    11,
					EndLine:   2,
					EndColumn: 17,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "const s = 'a';\nconst r = s!;",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "const s = 'a';\nconst r = (s satisfies string)!;",
						},
					},
				},
			},
		},
		{
			Code: "const s = 'a';\nconst r = <unknown>String(s);",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      2,
					Column:    20,
					EndLine:   2,
					EndColumn: 26,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "const s = 'a';\nconst r = <unknown>s;",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "const s = 'a';\nconst r = <unknown>(s satisfies string);",
						},
					},
				},
			},
		},
		{
			Code: "const n = 1;\nconst r = typeof Number(n);",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      2,
					Column:    18,
					EndLine:   2,
					EndColumn: 24,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "const n = 1;\nconst r = typeof n;",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "const n = 1;\nconst r = typeof (n satisfies number);",
						},
					},
				},
			},
		},
		{
			Code: "const s = 'a';\nconst r = void String(s);",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      2,
					Column:    16,
					EndLine:   2,
					EndColumn: 22,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "const s = 'a';\nconst r = void s;",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "const s = 'a';\nconst r = void (s satisfies string);",
						},
					},
				},
			},
		},
		{
			Code: "const a = 1\nString('x' + 'y')",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      2,
					Column:    1,
					EndLine:   2,
					EndColumn: 7,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "const a = 1\n;('x' + 'y')",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "const a = 1\n;('x' + 'y') satisfies string",
						},
					},
				},
			},
		},
		{
			Code: "const b = 1\n'' + ('x' + 'y')",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      2,
					Column:    1,
					EndLine:   2,
					EndColumn: 7,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "const b = 1\n;('x' + 'y')",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "const b = 1\n;('x' + 'y') satisfies string",
						},
					},
				},
			},
		},
		{
			Code: "const s = 'a'\nString(s).length",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      2,
					Column:    1,
					EndLine:   2,
					EndColumn: 7,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "const s = 'a'\ns.length",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "const s = 'a'\n;(s satisfies string).length",
						},
					},
				},
			},
		},
		{
			Code: "const a = 1\nString({} as unknown as string)",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      2,
					Column:    1,
					EndLine:   2,
					EndColumn: 7,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "const a = 1\n;({} as unknown as string)",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "const a = 1\n;({} as unknown as string) satisfies string",
						},
					},
				},
			},
		},
		{
			Code: "const a = 1\nString(`hello`)",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      2,
					Column:    1,
					EndLine:   2,
					EndColumn: 7,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "const a = 1\n;`hello`",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "const a = 1\n;`hello` satisfies string",
						},
					},
				},
			},
		},
		{
			Code: "const a = 1\nString(['x'][0])",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      2,
					Column:    1,
					EndLine:   2,
					EndColumn: 7,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "const a = 1\n;['x'][0]",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "const a = 1\n;['x'][0] satisfies string",
						},
					},
				},
			},
		},
		{
			Code: "declare const cond: boolean\ndeclare function foo(): void\nif (cond) foo()\nString('x' + 'y')",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      4,
					Column:    1,
					EndLine:   4,
					EndColumn: 7,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "declare const cond: boolean\ndeclare function foo(): void\nif (cond) foo()\n;('x' + 'y')",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "declare const cond: boolean\ndeclare function foo(): void\nif (cond) foo()\n;('x' + 'y') satisfies string",
						},
					},
				},
			},
		},
		{
			Code: "const a = 1;\nString('x' + 'y')",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      2,
					Column:    1,
					EndLine:   2,
					EndColumn: 7,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "const a = 1;\n('x' + 'y')",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "const a = 1;\n('x' + 'y') satisfies string",
						},
					},
				},
			},
		},
		{
			Code: "declare const cond: boolean\ndeclare function foo(): void\nif (cond) { foo() }\nString('x' + 'y')",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      4,
					Column:    1,
					EndLine:   4,
					EndColumn: 7,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "declare const cond: boolean\ndeclare function foo(): void\nif (cond) { foo() }\n('x' + 'y')",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "declare const cond: boolean\ndeclare function foo(): void\nif (cond) { foo() }\n('x' + 'y') satisfies string",
						},
					},
				},
			},
		},
		{
			Code: "declare const cond: boolean\nif (cond) String('x' + 'y')",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      2,
					Column:    11,
					EndLine:   2,
					EndColumn: 17,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "declare const cond: boolean\nif (cond) ('x' + 'y')",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "declare const cond: boolean\nif (cond) ('x' + 'y') satisfies string",
						},
					},
				},
			},
		},
		{
			Code: "~~0;",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      1,
					Column:    1,
					EndLine:   1,
					EndColumn: 3,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "0;",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "0 satisfies number;",
						},
					},
				},
			},
		},
		{
			Code: "const enum E { Small = 1 }\n~~E.Small;",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      2,
					Column:    1,
					EndLine:   2,
					EndColumn: 3,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "const enum E { Small = 1 }\nE.Small;",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "const enum E { Small = 1 }\nE.Small satisfies number;",
						},
					},
				},
			},
		},
		{
			Code: "declare const x: 1e2;\n~~x;",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      2,
					Column:    1,
					EndLine:   2,
					EndColumn: 3,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "declare const x: 1e2;\nx;",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "declare const x: 1e2;\nx satisfies number;",
						},
					},
				},
			},
		},
		{
			Code: "let s = 'a';\ndeclare const cond: boolean;\ndeclare function use(x: string): void;\nif (cond) s += ''\nelse use(s);",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      4,
					Column:    11,
					EndLine:   4,
					EndColumn: 18,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "let s = 'a';\ndeclare const cond: boolean;\ndeclare function use(x: string): void;\nif (cond) {}\nelse use(s);",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "let s = 'a';\ndeclare const cond: boolean;\ndeclare function use(x: string): void;\nif (cond) s satisfies string\nelse use(s);",
						},
					},
				},
			},
		},
		{
			Code: "let s = 'a';\ndeclare const cond: boolean;\ndo s += ''\nwhile (cond);",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      3,
					Column:    4,
					EndLine:   3,
					EndColumn: 11,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "let s = 'a';\ndeclare const cond: boolean;\ndo {}\nwhile (cond);",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "let s = 'a';\ndeclare const cond: boolean;\ndo s satisfies string\nwhile (cond);",
						},
					},
				},
			},
		},
		{
			Code: "let s = 'a';\nfor (;;) s += '';",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      2,
					Column:    10,
					EndLine:   2,
					EndColumn: 17,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "let s = 'a';\nfor (;;) {}",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "let s = 'a';\nfor (;;) s satisfies string;",
						},
					},
				},
			},
		},
		{
			Code: "let s = 'a';\nfor (const x of [1]) s += '';",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      2,
					Column:    22,
					EndLine:   2,
					EndColumn: 29,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "let s = 'a';\nfor (const x of [1]) {}",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "let s = 'a';\nfor (const x of [1]) s satisfies string;",
						},
					},
				},
			},
		},
		{
			Code: "let s = 'a';\nfor (const k in { a: 1 }) s += '';",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      2,
					Column:    27,
					EndLine:   2,
					EndColumn: 34,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "let s = 'a';\nfor (const k in { a: 1 }) {}",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "let s = 'a';\nfor (const k in { a: 1 }) s satisfies string;",
						},
					},
				},
			},
		},
		{
			Code: "let s = 'a';\nswitch (s) { default: s += ''; }",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      2,
					Column:    23,
					EndLine:   2,
					EndColumn: 30,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "let s = 'a';\nswitch (s) { default:  }",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "let s = 'a';\nswitch (s) { default: s satisfies string; }",
						},
					},
				},
			},
		},
		{
			Code: "let s = 'a'\nconst a = 1\ns += '';\n('x' + 'y')",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      3,
					Column:    1,
					EndLine:   3,
					EndColumn: 8,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "let s = 'a'\nconst a = 1\n;\n('x' + 'y')",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "let s = 'a'\nconst a = 1\ns satisfies string;\n('x' + 'y')",
						},
					},
				},
			},
		},
		{
			Code: "let s = 'a'\nconst a = 1\ns += '';\n[1, 2].forEach(() => {})",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      3,
					Column:    1,
					EndLine:   3,
					EndColumn: 8,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "let s = 'a'\nconst a = 1\n;\n[1, 2].forEach(() => {})",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "let s = 'a'\nconst a = 1\ns satisfies string;\n[1, 2].forEach(() => {})",
						},
					},
				},
			},
		},
		{
			Code: "let s = 'a'\nconst a = 1\ns += '';\n`hi`",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      3,
					Column:    1,
					EndLine:   3,
					EndColumn: 8,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "let s = 'a'\nconst a = 1\n;\n`hi`",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "let s = 'a'\nconst a = 1\ns satisfies string;\n`hi`",
						},
					},
				},
			},
		},
		{
			Code: "let s = 'a'\nconst a = 1\ns += '';\n`${s}`",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      3,
					Column:    1,
					EndLine:   3,
					EndColumn: 8,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "let s = 'a'\nconst a = 1\n;\n`${s}`",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "let s = 'a'\nconst a = 1\ns satisfies string;\n`${s}`",
						},
					},
				},
			},
		},
		{
			Code: "let s = 'a'\nconst a = 1\ns += '';\n/a/.source",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      3,
					Column:    1,
					EndLine:   3,
					EndColumn: 8,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "let s = 'a'\nconst a = 1\n;\n/a/.source",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "let s = 'a'\nconst a = 1\ns satisfies string;\n/a/.source",
						},
					},
				},
			},
		},
		{
			Code: "let s = 'a'\nconst a = 1\ns += '';\n/=a/.source",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      3,
					Column:    1,
					EndLine:   3,
					EndColumn: 8,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "let s = 'a'\nconst a = 1\n;\n/=a/.source",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "let s = 'a'\nconst a = 1\ns satisfies string;\n/=a/.source",
						},
					},
				},
			},
		},
		{
			Code: "let s = 'a'\nconst a = 1\ns += '';\n+s",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      3,
					Column:    1,
					EndLine:   3,
					EndColumn: 8,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "let s = 'a'\nconst a = 1\n;\n+s",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "let s = 'a'\nconst a = 1\ns satisfies string;\n+s",
						},
					},
				},
			},
		},
		{
			Code: "let s = 'a'\nconst a = 1\ns += '';\n-a",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      3,
					Column:    1,
					EndLine:   3,
					EndColumn: 8,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "let s = 'a'\nconst a = 1\n;\n-a",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "let s = 'a'\nconst a = 1\ns satisfies string;\n-a",
						},
					},
				},
			},
		},
		{
			Code: "let s = 'a'\nconst a = 1\ns += '';\n<string>s",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      3,
					Column:    1,
					EndLine:   3,
					EndColumn: 8,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "let s = 'a'\nconst a = 1\n;\n<string>s",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "let s = 'a'\nconst a = 1\ns satisfies string;\n<string>s",
						},
					},
				},
			},
		},
		{
			Code: "let s = 'a'\nconst a = 1;\ns += '';\n('x' + 'y')",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      3,
					Column:    1,
					EndLine:   3,
					EndColumn: 8,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "let s = 'a'\nconst a = 1;\n\n('x' + 'y')",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "let s = 'a'\nconst a = 1;\ns satisfies string;\n('x' + 'y')",
						},
					},
				},
			},
		},
		{
			Code: "let s = 'a'\nconst a = 1\ns += '';\ns.length",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      3,
					Column:    1,
					EndLine:   3,
					EndColumn: 8,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "let s = 'a'\nconst a = 1\n\ns.length",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "let s = 'a'\nconst a = 1\ns satisfies string;\ns.length",
						},
					},
				},
			},
		},
		{
			Code: "const s = 'a';\nconst r = (String(s))!;",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      2,
					Column:    12,
					EndLine:   2,
					EndColumn: 18,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "const s = 'a';\nconst r = (s)!;",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "const s = 'a';\nconst r = (s satisfies string)!;",
						},
					},
				},
			},
		},
		{
			Code: "declare const obj: Record<string, string>;\ndelete String(obj.a);",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      2,
					Column:    8,
					EndLine:   2,
					EndColumn: 14,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "declare const obj: Record<string, string>;\ndelete obj.a;",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "declare const obj: Record<string, string>;\ndelete (obj.a satisfies string);",
						},
					},
				},
			},
		},
		{
			Code: "declare const obj: Record<string, unknown>;\nconst s = 'a';\ndelete obj[String(s)];",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      3,
					Column:    12,
					EndLine:   3,
					EndColumn: 18,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "declare const obj: Record<string, unknown>;\nconst s = 'a';\ndelete obj[s];",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "declare const obj: Record<string, unknown>;\nconst s = 'a';\ndelete obj[s satisfies string];",
						},
					},
				},
			},
		},
		{
			Code: "const s = 'a';\nconst r = String(s) as unknown;",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      2,
					Column:    11,
					EndLine:   2,
					EndColumn: 17,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "const s = 'a';\nconst r = s as unknown;",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "const s = 'a';\nconst r = s satisfies string as unknown;",
						},
					},
				},
			},
		},
		{
			Code: "const s = 'a';\nconst r = String(s) satisfies unknown;",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      2,
					Column:    11,
					EndLine:   2,
					EndColumn: 17,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "const s = 'a';\nconst r = s satisfies unknown;",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "const s = 'a';\nconst r = s satisfies string satisfies unknown;",
						},
					},
				},
			},
		},
		{
			Code: "const n = 1;\nconst r = Number(n) ** 2;",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      2,
					Column:    11,
					EndLine:   2,
					EndColumn: 17,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "const n = 1;\nconst r = n ** 2;",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "const n = 1;\nconst r = (n satisfies number) ** 2;",
						},
					},
				},
			},
		},
		{
			Code: "async function f(s: string) { return await String(s); }",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      1,
					Column:    44,
					EndLine:   1,
					EndColumn: 50,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "async function f(s: string) { return await s; }",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "async function f(s: string) { return await (s satisfies string); }",
						},
					},
				},
			},
		},
		{
			Code: "const r = Number(1).toFixed();",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      1,
					Column:    11,
					EndLine:   1,
					EndColumn: 17,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "const r = (1).toFixed();",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "const r = (1 satisfies number).toFixed();",
						},
					},
				},
			},
		},
		{
			Code: "const r = Number(1_000).toFixed();",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      1,
					Column:    11,
					EndLine:   1,
					EndColumn: 17,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "const r = (1_000).toFixed();",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "const r = (1_000 satisfies number).toFixed();",
						},
					},
				},
			},
		},
		{
			Code: "const r = Number(1.5).toFixed();",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      1,
					Column:    11,
					EndLine:   1,
					EndColumn: 17,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "const r = 1.5.toFixed();",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "const r = (1.5 satisfies number).toFixed();",
						},
					},
				},
			},
		},
		{
			Code: "const r = Number(1)?.toFixed();",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      1,
					Column:    11,
					EndLine:   1,
					EndColumn: 17,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "const r = 1?.toFixed();",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "const r = (1 satisfies number)?.toFixed();",
						},
					},
				},
			},
		},
		{
			Code: "const a = 1\nNumber(2).toFixed()",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      2,
					Column:    1,
					EndLine:   2,
					EndColumn: 7,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "const a = 1\n;(2).toFixed()",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "const a = 1\n;(2 satisfies number).toFixed()",
						},
					},
				},
			},
		},
		{
			Code: "declare const Ctor: { new (): string };\nconst r = String(new Ctor).length;",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      2,
					Column:    11,
					EndLine:   2,
					EndColumn: 17,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "declare const Ctor: { new (): string };\nconst r = (new Ctor).length;",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "declare const Ctor: { new (): string };\nconst r = ((new Ctor) satisfies string).length;",
						},
					},
				},
			},
		},
		{
			Code: "declare const Ctor: { new (): string };\nconst r = String(new Ctor()).length;",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      2,
					Column:    11,
					EndLine:   2,
					EndColumn: 17,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "declare const Ctor: { new (): string };\nconst r = new Ctor().length;",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "declare const Ctor: { new (): string };\nconst r = (new Ctor() satisfies string).length;",
						},
					},
				},
			},
		},
		{
			Code: "String({ a: 'x' }.a);",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      1,
					Column:    1,
					EndLine:   1,
					EndColumn: 7,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "({ a: 'x' }.a);",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "({ a: 'x' }.a satisfies string);",
						},
					},
				},
			},
		},
		{
			Code: "String({ a: 'x' }.a).length;",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      1,
					Column:    1,
					EndLine:   1,
					EndColumn: 7,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "({ a: 'x' }.a).length;",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "({ a: 'x' }.a satisfies string).length;",
						},
					},
				},
			},
		},
		{
			Code: "const f = () => String({ a: 'x' }.a);",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      1,
					Column:    17,
					EndLine:   1,
					EndColumn: 23,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "const f = () => ({ a: 'x' }.a);",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "const f = () => ({ a: 'x' }.a satisfies string);",
						},
					},
				},
			},
		},
		{
			Code: "String(function () { return 'x'; }());",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      1,
					Column:    1,
					EndLine:   1,
					EndColumn: 7,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "(function () { return 'x'; }());",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "(function () { return 'x'; }() satisfies string);",
						},
					},
				},
			},
		},
		{
			Code: "String(async function () {}.name);",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      1,
					Column:    1,
					EndLine:   1,
					EndColumn: 7,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "(async function () {}.name);",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "(async function () {}.name satisfies string);",
						},
					},
				},
			},
		},
		{
			Code: "String(class { static a = 'x'; }.a);",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      1,
					Column:    1,
					EndLine:   1,
					EndColumn: 7,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "(class { static a = 'x'; }.a);",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "(class { static a = 'x'; }.a satisfies string);",
						},
					},
				},
			},
		},
		{
			Code: "declare function dec(c: any): any;\nString(@dec class { static a = 'x'; }.a);",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      2,
					Column:    1,
					EndLine:   2,
					EndColumn: 7,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "declare function dec(c: any): any;\n(@dec class { static a = 'x'; }.a);",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "declare function dec(c: any): any;\n(@dec class { static a = 'x'; }.a satisfies string);",
						},
					},
				},
			},
		},
		{
			Code: "const a = 1\nString({ a: 'x' }.a)",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      2,
					Column:    1,
					EndLine:   2,
					EndColumn: 7,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "const a = 1\n;({ a: 'x' }.a)",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "const a = 1\n;({ a: 'x' }.a satisfies string)",
						},
					},
				},
			},
		},
		{
			Code: "const n = 1;\nconst r = typeof+n;",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      2,
					Column:    17,
					EndLine:   2,
					EndColumn: 18,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "const n = 1;\nconst r = typeof n;",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "const n = 1;\nconst r = typeof(n satisfies number);",
						},
					},
				},
			},
		},
		{
			Code: "const n = 1;\nfunction f() { return+n; }",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      2,
					Column:    22,
					EndLine:   2,
					EndColumn: 23,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "const n = 1;\nfunction f() { return n; }",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "const n = 1;\nfunction f() { return n satisfies number; }",
						},
					},
				},
			},
		},
		{
			Code: "const s = 'a';\nfunction f() { return'' + s; }",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      2,
					Column:    22,
					EndLine:   2,
					EndColumn: 27,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "const s = 'a';\nfunction f() { return s; }",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "const s = 'a';\nfunction f() { return s satisfies string; }",
						},
					},
				},
			},
		},
		{
			Code: "const r = (10/Number(/a/.source.length));",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      1,
					Column:    15,
					EndLine:   1,
					EndColumn: 21,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "const r = (10/ /a/.source.length);",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "const r = (10/(/a/.source.length satisfies number));",
						},
					},
				},
			},
		},
		{
			Code: "const r = /* c */Number(/a/.source.length);",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      1,
					Column:    18,
					EndLine:   1,
					EndColumn: 24,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "const r = /* c *//a/.source.length;",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "const r = /* c *//a/.source.length satisfies number;",
						},
					},
				},
			},
		},
		{
			Code: "const s = 'a';\nconst r = String(s)as unknown;",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      2,
					Column:    11,
					EndLine:   2,
					EndColumn: 17,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "const s = 'a';\nconst r = s as unknown;",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "const s = 'a';\nconst r = s satisfies string as unknown;",
						},
					},
				},
			},
		},
		{
			Code: "const s = 'a';\nconst r = s + ''in { a: 1 };",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      2,
					Column:    12,
					EndLine:   2,
					EndColumn: 17,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "const s = 'a';\nconst r = s in { a: 1 };",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "const s = 'a';\nconst r = (s satisfies string)in { a: 1 };",
						},
					},
				},
			},
		},
		{
			Code: "const a = 1\nString(/a/.source)",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      2,
					Column:    1,
					EndLine:   2,
					EndColumn: 7,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "const a = 1\n;/a/.source",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "const a = 1\n;/a/.source satisfies string",
						},
					},
				},
			},
		},
		{
			Code: "const a = 1\nNumber(-1)",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      2,
					Column:    1,
					EndLine:   2,
					EndColumn: 7,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "const a = 1\n;(-1)",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "const a = 1\n;(-1) satisfies number",
						},
					},
				},
			},
		},
		{
			Code: "const a = 1\nString('x' + 'y').length",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      2,
					Column:    1,
					EndLine:   2,
					EndColumn: 7,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "const a = 1\n;('x' + 'y').length",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "const a = 1\n;(('x' + 'y') satisfies string).length",
						},
					},
				},
			},
		},
		{
			Code: "const a = 1\n/* comment */\nString('x' + 'y')",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      3,
					Column:    1,
					EndLine:   3,
					EndColumn: 7,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "const a = 1\n/* comment */\n;('x' + 'y')",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "const a = 1\n/* comment */\n;('x' + 'y') satisfies string",
						},
					},
				},
			},
		},
		{
			Code: "declare function foo(x: string): void\nconst a = 1\nfoo(String('x' + 'y'))",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      3,
					Column:    5,
					EndLine:   3,
					EndColumn: 11,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "declare function foo(x: string): void\nconst a = 1\nfoo(('x' + 'y'))",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "declare function foo(x: string): void\nconst a = 1\nfoo(('x' + 'y') satisfies string)",
						},
					},
				},
			},
		},
		{
			Code: "function f() {}\nString('x' + 'y')",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      2,
					Column:    1,
					EndLine:   2,
					EndColumn: 7,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "function f() {}\n('x' + 'y')",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "function f() {}\n('x' + 'y') satisfies string",
						},
					},
				},
			},
		},
		{
			Code: "declare function f(): void\nString('x' + 'y')",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      2,
					Column:    1,
					EndLine:   2,
					EndColumn: 7,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "declare function f(): void\n;('x' + 'y')",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "declare function f(): void\n;('x' + 'y') satisfies string",
						},
					},
				},
			},
		},
		{
			Code: "const f = function() {}\nString('x' + 'y')",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      2,
					Column:    1,
					EndLine:   2,
					EndColumn: 7,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "const f = function() {}\n;('x' + 'y')",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "const f = function() {}\n;('x' + 'y') satisfies string",
						},
					},
				},
			},
		},
		{
			Code: "class C {}\nString('x' + 'y')",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      2,
					Column:    1,
					EndLine:   2,
					EndColumn: 7,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "class C {}\n('x' + 'y')",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "class C {}\n('x' + 'y') satisfies string",
						},
					},
				},
			},
		},
		{
			Code: "interface I {}\nString('x' + 'y')",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      2,
					Column:    1,
					EndLine:   2,
					EndColumn: 7,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "interface I {}\n('x' + 'y')",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "interface I {}\n('x' + 'y') satisfies string",
						},
					},
				},
			},
		},
		{
			Code: "enum E { A }\nString('x' + 'y')",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      2,
					Column:    1,
					EndLine:   2,
					EndColumn: 7,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "enum E { A }\n('x' + 'y')",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "enum E { A }\n('x' + 'y') satisfies string",
						},
					},
				},
			},
		},
		{
			Code: "namespace N {}\nString('x' + 'y')",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      2,
					Column:    1,
					EndLine:   2,
					EndColumn: 7,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "namespace N {}\n('x' + 'y')",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "namespace N {}\n('x' + 'y') satisfies string",
						},
					},
				},
			},
		},
		{
			Code: "namespace A.B {}\nString('x' + 'y')",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      2,
					Column:    1,
					EndLine:   2,
					EndColumn: 7,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "namespace A.B {}\n('x' + 'y')",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "namespace A.B {}\n('x' + 'y') satisfies string",
						},
					},
				},
			},
		},
		{
			Code: "switch (1) {}\nString('x' + 'y')",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      2,
					Column:    1,
					EndLine:   2,
					EndColumn: 7,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "switch (1) {}\n('x' + 'y')",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "switch (1) {}\n('x' + 'y') satisfies string",
						},
					},
				},
			},
		},
		{
			Code: "try {} catch {}\nString('x' + 'y')",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      2,
					Column:    1,
					EndLine:   2,
					EndColumn: 7,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "try {} catch {}\n('x' + 'y')",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "try {} catch {}\n('x' + 'y') satisfies string",
						},
					},
				},
			},
		},
		{
			Code: "declare const cond: boolean\ndo {} while (cond)\nString('x' + 'y')",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      3,
					Column:    1,
					EndLine:   3,
					EndColumn: 7,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "declare const cond: boolean\ndo {} while (cond)\n('x' + 'y')",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "declare const cond: boolean\ndo {} while (cond)\n('x' + 'y') satisfies string",
						},
					},
				},
			},
		},
		{
			Code: "declare const cond: boolean\ndeclare function foo(): void\nif (cond) { foo() } else foo()\nString('x' + 'y')",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      4,
					Column:    1,
					EndLine:   4,
					EndColumn: 7,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "declare const cond: boolean\ndeclare function foo(): void\nif (cond) { foo() } else foo()\n;('x' + 'y')",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "declare const cond: boolean\ndeclare function foo(): void\nif (cond) { foo() } else foo()\n;('x' + 'y') satisfies string",
						},
					},
				},
			},
		},
		{
			Code: "declare const cond: boolean\ndeclare function foo(): void\nif (cond) foo(); else { foo() }\nString('x' + 'y')",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      4,
					Column:    1,
					EndLine:   4,
					EndColumn: 7,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "declare const cond: boolean\ndeclare function foo(): void\nif (cond) foo(); else { foo() }\n('x' + 'y')",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "declare const cond: boolean\ndeclare function foo(): void\nif (cond) foo(); else { foo() }\n('x' + 'y') satisfies string",
						},
					},
				},
			},
		},
		{
			Code: "declare const cond: boolean\ndeclare function foo(): void\nwhile (cond) { foo() }\nString('x' + 'y')",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      4,
					Column:    1,
					EndLine:   4,
					EndColumn: 7,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "declare const cond: boolean\ndeclare function foo(): void\nwhile (cond) { foo() }\n('x' + 'y')",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "declare const cond: boolean\ndeclare function foo(): void\nwhile (cond) { foo() }\n('x' + 'y') satisfies string",
						},
					},
				},
			},
		},
		{
			Code: "declare const cond: boolean\ndeclare function foo(): void\nwhile (cond) foo()\nString('x' + 'y')",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      4,
					Column:    1,
					EndLine:   4,
					EndColumn: 7,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "declare const cond: boolean\ndeclare function foo(): void\nwhile (cond) foo()\n;('x' + 'y')",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "declare const cond: boolean\ndeclare function foo(): void\nwhile (cond) foo()\n;('x' + 'y') satisfies string",
						},
					},
				},
			},
		},
		{
			Code: "declare function foo(): void\nfor (let i = 0; i < 1; i++) { foo() }\nString('x' + 'y')",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      3,
					Column:    1,
					EndLine:   3,
					EndColumn: 7,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "declare function foo(): void\nfor (let i = 0; i < 1; i++) { foo() }\n('x' + 'y')",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "declare function foo(): void\nfor (let i = 0; i < 1; i++) { foo() }\n('x' + 'y') satisfies string",
						},
					},
				},
			},
		},
		{
			Code: "declare function foo(): void\nfor (const k in { a: 1 }) { foo() }\nString('x' + 'y')",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      3,
					Column:    1,
					EndLine:   3,
					EndColumn: 7,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "declare function foo(): void\nfor (const k in { a: 1 }) { foo() }\n('x' + 'y')",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "declare function foo(): void\nfor (const k in { a: 1 }) { foo() }\n('x' + 'y') satisfies string",
						},
					},
				},
			},
		},
		{
			Code: "declare function foo(): void\nfor (const v of [1]) { foo() }\nString('x' + 'y')",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      3,
					Column:    1,
					EndLine:   3,
					EndColumn: 7,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "declare function foo(): void\nfor (const v of [1]) { foo() }\n('x' + 'y')",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "declare function foo(): void\nfor (const v of [1]) { foo() }\n('x' + 'y') satisfies string",
						},
					},
				},
			},
		},
		{
			Code: "declare function foo(): void\nlabel: { foo() }\nString('x' + 'y')",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      3,
					Column:    1,
					EndLine:   3,
					EndColumn: 7,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "declare function foo(): void\nlabel: { foo() }\n('x' + 'y')",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "declare function foo(): void\nlabel: { foo() }\n('x' + 'y') satisfies string",
						},
					},
				},
			},
		},
		{
			Code: "declare function foo(): void\nlabel: foo()\nString('x' + 'y')",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unnecessaryTypeConversion",
					Line:      3,
					Column:    1,
					EndLine:   3,
					EndColumn: 7,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestRemove",
							Output:    "declare function foo(): void\nlabel: foo()\n;('x' + 'y')",
						},
						{
							MessageId: "suggestSatisfies",
							Output:    "declare function foo(): void\nlabel: foo()\n;('x' + 'y') satisfies string",
						},
					},
				},
			},
		},
	})
}
