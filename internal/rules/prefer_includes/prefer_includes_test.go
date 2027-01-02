package prefer_includes

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestPreferIncludesRule(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &PreferIncludesRule, []rule_tester.ValidTestCase{
		{Code: `
      function f(a: string): void {
        a.indexOf(b);
      }
    `},
		{Code: `
      function f(a: string): void {
        a.indexOf(b) + 0;
      }
    `},
		{Code: `
      function f(a: string | { value: string }): void {
        a.indexOf(b) !== -1;
      }
    `},
		{Code: `
      type UserDefined = {
        indexOf(x: any): number; // don't have 'includes'
      };
      function f(a: UserDefined): void {
        a.indexOf(b) !== -1;
      }
    `},
		{Code: `
      type UserDefined = {
        indexOf(x: any, fromIndex?: number): number;
        includes(x: any): boolean; // different parameters
      };
      function f(a: UserDefined): void {
        a.indexOf(b) !== -1;
      }
    `},
		{Code: `
      type UserDefined = {
        indexOf(x: any, fromIndex?: number): number;
        includes(x: any, fromIndex: number): boolean; // different parameters
      };
      function f(a: UserDefined): void {
        a.indexOf(b) !== -1;
      }
    `},
		{Code: `
      type UserDefined = {
        indexOf(x: any, fromIndex?: number): number;
        includes: boolean; // different type
      };
      function f(a: UserDefined): void {
        a.indexOf(b) !== -1;
      }
    `},
		{Code: `
      function f(a: string): void {
        /bar/i.test(a);
      }
    `},
		{Code: `
      function f(a: string): void {
        /foo[rz]/.test(a);
      }
    `},
		{Code: `
      function f(a: string): void {
        /foo|bar/.test(a);
      }
    `},
		{Code: `
      function f(a: string): void {
        /bar/.test();
      }
    `},
		{Code: `
      function f(a: string): void {
        something.test(a);
      }
    `},
		{Code: `
      const pattern = new RegExp('bar');
      function f(a) {
        return pattern.test(a);
      }
    `},
		{Code: `
      const numbers = /\d/;
      function f(password: string): void {
        if (numbers.test(password)) {
          // Should not be flagged - \d is a regex metacharacter
        }
      }
    `},
		{Code: `
      function f(password: string): void {
        /\d/.test(password);
      }
    `},
		{Code: `
      function f(text: string): void {
        /\w+/.test(text);
      }
    `},
		{Code: `
      function f(text: string): void {
        /\s/.test(text);
      }
    `},
		{Code: `
      function f(body: string): void {
        /scopeName\\?":\\?"source\./.test(body);
      }
    `},
		{Code: `
      function f(body: string): void {
        /a\\?b/.test(body);
      }
    `},
		{Code: `
      function f(body: string): void {
        /a\\+/.test(body);
      }
    `},
		{Code: `
      function f(body: string): void {
        /a\\\d/.test(body);
      }
    `},
		{Code: `
      let re = /abc/;
      re = /xyz/;
      export const found = re.test('xyz');
    `},
		{Code: `
      const re = new RegExp('abc', 'i');
      function matches(s: string) {
        return re.test(s);
      }
    `},
		{Code: `
      declare const flags: string;
      const re = new RegExp('abc', flags);
      function matches(s: string) {
        return re.test(s);
      }
    `},
		{Code: `
      declare const s: string;
      export function withShadowedRegExp(RegExp: new (s: string) => { test(x: string): boolean }) {
        const r = new RegExp('a');
        return r.test(s);
      }
    `},
		{Code: `
      const RegExp = class {
        constructor(private readonly pattern: string) {}
        test(x: string): boolean {
          return x === this.pattern;
        }
      };
      const r = new RegExp('a');
      export function exact(s: string) {
        return r.test(s);
      }
    `},
		{Code: `
      declare module 'regexp-shadow' {
        export class RegExp {
          constructor(pattern: string);
          test(x: string): boolean;
        }
      }
      import { RegExp } from 'regexp-shadow';
      const r = new RegExp('a');
      export function imported(s: string) {
        return r.test(s);
      }
    `},
	}, []rule_tester.InvalidTestCase{
		{
			Code: `
        function f(a: string): void {
          a.indexOf(b) !== -1;
        }
      `,
			Output: []string{`
        function f(a: string): void {
          a.includes(b);
        }
      `},
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "preferIncludes",
					Line:      3,
					Column:    11,
				},
			},
		},
		// != -1
		{
			Code: `
        function f(a: string): void {
          a.indexOf(b) != -1;
        }
      `,
			Output: []string{`
        function f(a: string): void {
          a.includes(b);
        }
      `},
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "preferIncludes",
					Line:      3,
					Column:    11,
				},
			},
		},
		{
			Code: `
        function f(a: string): void {
          a.indexOf(b) > -1;
        }
      `,
			Output: []string{`
        function f(a: string): void {
          a.includes(b);
        }
      `},
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "preferIncludes",
					Line:      3,
					Column:    11,
				},
			},
		},
		{
			Code: `
        function f(a: string): void {
          a.indexOf(b) >= 0;
        }
      `,
			Output: []string{`
        function f(a: string): void {
          a.includes(b);
        }
      `},
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "preferIncludes",
				},
			},
		},
		// Negative checks: === -1
		{
			Code: `
        function f(a: string): void {
          a.indexOf(b) === -1;
        }
      `,
			Output: []string{`
        function f(a: string): void {
          !a.includes(b);
        }
      `},
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "preferIncludes",
				},
			},
		},
		// == -1
		{
			Code: `
        function f(a: string): void {
          a.indexOf(b) == -1;
        }
      `,
			Output: []string{`
        function f(a: string): void {
          !a.includes(b);
        }
      `},
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "preferIncludes",
					Line:      3,
					Column:    11,
				},
			},
		},
		{
			Code: `
        function f(a: string): void {
          a.indexOf(b) <= -1;
        }
      `,
			Output: []string{`
        function f(a: string): void {
          !a.includes(b);
        }
      `},
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "preferIncludes",
					Line:      3,
					Column:    11,
				},
			},
		},
		// < 0
		{
			Code: `
        function f(a: string): void {
          a.indexOf(b) < 0;
        }
      `,
			Output: []string{`
        function f(a: string): void {
          !a.includes(b);
        }
      `},
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "preferIncludes",
					Line:      3,
					Column:    11,
				},
			},
		},
		{
			Code: `
        function f(a?: string): void {
          a?.indexOf(b) === -1;
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "preferIncludes",
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "preferIncludesSuggestion",
							Output: `
        function f(a?: string): void {
          !a?.includes(b);
        }
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        function f(a?: string): void {
          a?.indexOf(b) !== -1;
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "preferIncludes",
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "preferIncludesSuggestion",
							Output: `
        function f(a?: string): void {
          a?.includes(b);
        }
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        function f(a: string): void {
          /bar/.test(a);
        }
      `,
			Output: []string{`
        function f(a: string): void {
          a.includes('bar');
        }
      `},
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "preferStringIncludes",
				},
			},
		},
		{
			Code: `
        function f(a: string): void {
          /bar/.test((1 + 1, a));
        }
      `,
			Output: []string{`
        function f(a: string): void {
          (1 + 1, a).includes('bar');
        }
      `},
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "preferStringIncludes",
				},
			},
		},
		{
			Code: `
        function f(a: string): void {
          /\\0'\\\\\\n\\r\\v\\t\\f/.test(a);
        }
      `,
			Output: []string{`
        function f(a: string): void {
          a.includes('\\0\'\\\\\\n\\r\\v\\t\\f');
        }
      `},
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "preferStringIncludes",
				},
			},
		},
		{
			Code: `
        const pattern = new RegExp('bar');
        function f(a: string): void {
          pattern.test(a);
        }
      `,
			Output: []string{`
        const pattern = new RegExp('bar');
        function f(a: string): void {
          a.includes('bar');
        }
      `},
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "preferStringIncludes",
				},
			},
		},
		{
			Code: `
        const pattern = /bar/;
        function f(a: string, b: string): void {
          pattern.test(a + b);
        }
      `,
			Output: []string{`
        const pattern = /bar/;
        function f(a: string, b: string): void {
          (a + b).includes('bar');
        }
      `},
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "preferStringIncludes",
				},
			},
		},
		{
			Code: `
        function f(a: any[]): void {
          a.indexOf(b) !== -1;
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "preferIncludes",
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "preferIncludesSuggestion",
							Output: `
        function f(a: any[]): void {
          a.includes(b);
        }
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        function f(a: ReadonlyArray<any>): void {
          a.indexOf(b) !== -1;
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "preferIncludes",
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "preferIncludesSuggestion",
							Output: `
        function f(a: ReadonlyArray<any>): void {
          a.includes(b);
        }
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        function f(a: Int8Array): void {
          a.indexOf(b) !== -1;
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "preferIncludes",
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "preferIncludesSuggestion",
							Output: `
        function f(a: Int8Array): void {
          a.includes(b);
        }
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        function f(a: Int16Array): void {
          a.indexOf(b) !== -1;
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "preferIncludes",
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "preferIncludesSuggestion",
							Output: `
        function f(a: Int16Array): void {
          a.includes(b);
        }
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        function f(a: Int32Array): void {
          a.indexOf(b) !== -1;
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "preferIncludes",
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "preferIncludesSuggestion",
							Output: `
        function f(a: Int32Array): void {
          a.includes(b);
        }
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        function f(a: Uint8Array): void {
          a.indexOf(b) !== -1;
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "preferIncludes",
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "preferIncludesSuggestion",
							Output: `
        function f(a: Uint8Array): void {
          a.includes(b);
        }
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        function f(a: Uint16Array): void {
          a.indexOf(b) !== -1;
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "preferIncludes",
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "preferIncludesSuggestion",
							Output: `
        function f(a: Uint16Array): void {
          a.includes(b);
        }
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        function f(a: Uint32Array): void {
          a.indexOf(b) !== -1;
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "preferIncludes",
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "preferIncludesSuggestion",
							Output: `
        function f(a: Uint32Array): void {
          a.includes(b);
        }
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        function f(a: Float32Array): void {
          a.indexOf(b) !== -1;
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "preferIncludes",
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "preferIncludesSuggestion",
							Output: `
        function f(a: Float32Array): void {
          a.includes(b);
        }
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        function f(a: Float64Array): void {
          a.indexOf(b) !== -1;
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "preferIncludes",
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "preferIncludesSuggestion",
							Output: `
        function f(a: Float64Array): void {
          a.includes(b);
        }
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        function f<T>(a: T[] | ReadonlyArray<T>): void {
          a.indexOf(b) !== -1;
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "preferIncludes",
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "preferIncludesSuggestion",
							Output: `
        function f<T>(a: T[] | ReadonlyArray<T>): void {
          a.includes(b);
        }
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        function f<
          T,
          U extends
            | T[]
            | ReadonlyArray<T>
            | Int8Array
            | Uint8Array
            | Int16Array
            | Uint16Array
            | Int32Array
            | Uint32Array
            | Float32Array
            | Float64Array,
        >(a: U): void {
          a.indexOf(b) !== -1;
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "preferIncludes",
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "preferIncludesSuggestion",
							Output: `
        function f<
          T,
          U extends
            | T[]
            | ReadonlyArray<T>
            | Int8Array
            | Uint8Array
            | Int16Array
            | Uint16Array
            | Int32Array
            | Uint32Array
            | Float32Array
            | Float64Array,
        >(a: U): void {
          a.includes(b);
        }
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        type UserDefined = {
          indexOf(x: any): number;
          includes(x: any): boolean;
        };
        function f(a: UserDefined): void {
          a.indexOf(b) !== -1;
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "preferIncludes",
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "preferIncludesSuggestion",
							Output: `
        type UserDefined = {
          indexOf(x: any): number;
          includes(x: any): boolean;
        };
        function f(a: UserDefined): void {
          a.includes(b);
        }
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        function f(a: Readonly<any[]>): void {
          a.indexOf(b) !== -1;
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "preferIncludes",
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "preferIncludesSuggestion",
							Output: `
        function f(a: Readonly<any[]>): void {
          a.includes(b);
        }
      `,
						},
					},
				},
			},
		},

		// Type variations: any[]
		{
			Code: `
        declare const b: any;
        function f(a: any[]): void {
          a.indexOf(b) !== -1;
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "preferIncludes",
					Line:      4,
					Column:    11,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "preferIncludesSuggestion",
							Output: `
        declare const b: any;
        function f(a: any[]): void {
          a.includes(b);
        }
      `,
						},
					},
				},
			},
		},
		// ReadonlyArray
		{
			Code: `
        declare const b: any;
        function f(a: ReadonlyArray<any>): void {
          a.indexOf(b) !== -1;
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "preferIncludes",
					Line:      4,
					Column:    11,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "preferIncludesSuggestion",
							Output: `
        declare const b: any;
        function f(a: ReadonlyArray<any>): void {
          a.includes(b);
        }
      `,
						},
					},
				},
			},
		},
		// TypedArrays
		{
			Code: `
        declare const b: any;
        function f(a: Int8Array): void {
          a.indexOf(b) !== -1;
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "preferIncludes",
					Line:      4,
					Column:    11,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "preferIncludesSuggestion",
							Output: `
        declare const b: any;
        function f(a: Int8Array): void {
          a.includes(b);
        }
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        declare const b: any;
        function f(a: Uint32Array): void {
          a.indexOf(b) !== -1;
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "preferIncludes",
					Line:      4,
					Column:    11,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "preferIncludesSuggestion",
							Output: `
        declare const b: any;
        function f(a: Uint32Array): void {
          a.includes(b);
        }
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        declare const b: any;
        function f(a: Float64Array): void {
          a.indexOf(b) !== -1;
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "preferIncludes",
					Line:      4,
					Column:    11,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "preferIncludesSuggestion",
							Output: `
        declare const b: any;
        function f(a: Float64Array): void {
          a.includes(b);
        }
      `,
						},
					},
				},
			},
		},
		// Generic union type
		{
			Code: `
        declare const b: any;
        function f<T>(a: T[] | ReadonlyArray<T>): void {
          a.indexOf(b) !== -1;
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "preferIncludes",
					Line:      4,
					Column:    11,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "preferIncludesSuggestion",
							Output: `
        declare const b: any;
        function f<T>(a: T[] | ReadonlyArray<T>): void {
          a.includes(b);
        }
      `,
						},
					},
				},
			},
		},
		// Custom type with both methods
		{
			Code: `
        declare const b: any;
        type UserDefined = {
          indexOf(x: any): number;
          includes(x: any): boolean;
        };
        function f(a: UserDefined): void {
          a.indexOf(b) !== -1;
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "preferIncludes",
					Line:      8,
					Column:    11,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "preferIncludesSuggestion",
							Output: `
        declare const b: any;
        type UserDefined = {
          indexOf(x: any): number;
          includes(x: any): boolean;
        };
        function f(a: UserDefined): void {
          a.includes(b);
        }
      `,
						},
					},
				},
			},
		},
		// Readonly wrapper
		{
			Code: `
        declare const b: any;
        function f(a: Readonly<any[]>): void {
          a.indexOf(b) !== -1;
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "preferIncludes",
					Line:      4,
					Column:    11,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "preferIncludesSuggestion",
							Output: `
        declare const b: any;
        function f(a: Readonly<any[]>): void {
          a.includes(b);
        }
      `,
						},
					},
				},
			},
		},
		// RegExp.test() patterns - basic literal
		{
			Code: `
        function f(a: string): void {
          /word/.test(a);
        }
      `,
			Output: []string{`
        function f(a: string): void {
          a.includes('word');
        }
      `},
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "preferStringIncludes",
					Line:      3,
					Column:    11,
				},
			},
		},
		// Test escape sequences - matching TS version test
		{
			Code: `
        function f(a: string): void {
          /\0'\\n\r\v\t\f/.test(a);
        }
      `,
			Output: []string{`
        function f(a: string): void {
          a.includes('\u0000\'\\n\r\v\t\f');
        }
      `},
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "preferStringIncludes",
					Line:      3,
					Column:    11,
				},
			},
		},
		// RegExp constructor with variable reference
		{
			Code: `
        const pattern = new RegExp('word');
        function f(a: string): void {
          pattern.test(a);
        }
      `,
			Output: []string{`
        const pattern = new RegExp('word');
        function f(a: string): void {
          a.includes('word');
        }
      `},
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "preferStringIncludes",
					Line:      4,
					Column:    11,
				},
			},
		},
		// Binary expression argument
		{
			Code: `
        const pattern = /word/;
        function f(a: string, b: string): void {
          pattern.test(a + b);
        }
      `,
			Output: []string{`
        const pattern = /word/;
        function f(a: string, b: string): void {
          (a + b).includes('word');
        }
      `},
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "preferStringIncludes",
					Line:      4,
					Column:    11,
				},
			},
		},
		// Unicode characters in regex pattern
		{
			Code: `
        function f(a: string): void {
          /café/.test(a);
        }
      `,
			Output: []string{`
        function f(a: string): void {
          a.includes('café');
        }
      `},
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "preferStringIncludes",
					Line:      3,
					Column:    11,
				},
			},
		},
		// Unicode in RegExp constructor
		{
			Code: `
        const pattern = new RegExp('café');
        function f(a: string): void {
          pattern.test(a);
        }
      `,
			Output: []string{`
        const pattern = new RegExp('café');
        function f(a: string): void {
          a.includes('café');
        }
      `},
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "preferStringIncludes",
					Line:      4,
					Column:    11,
				},
			},
		},
		// Test with SequenceExpression - should add parens
		{
			Code: `
        function f(a: string): void {
          /word/.test((1 + 1, a));
        }
      `,
			Output: []string{`
        function f(a: string): void {
          (1 + 1, a).includes('word');
        }
      `},
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "preferStringIncludes",
					Line:      3,
					Column:    11,
				},
			},
		},
		// Variable reference to regex literal
		{
			Code: `
        const pattern = /word/;
        function f(a: string): void {
          pattern.test(a);
        }
      `,
			Output: []string{`
        const pattern = /word/;
        function f(a: string): void {
          a.includes('word');
        }
      `},
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "preferStringIncludes",
					Line:      4,
					Column:    11,
				},
			},
		},
		// Method call as argument - no parens needed
		{
			Code: `
        function getString(): string { return "test"; }
        function f(): void {
          /word/.test(getString());
        }
      `,
			Output: []string{`
        function getString(): string { return "test"; }
        function f(): void {
          getString().includes('word');
        }
      `},
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "preferStringIncludes",
					Line:      4,
					Column:    11,
				},
			},
		},
		// Property access as argument - no parens needed
		{
			Code: `
        function f(obj: { value: string }): void {
          /word/.test(obj.value);
        }
      `,
			Output: []string{`
        function f(obj: { value: string }): void {
          obj.value.includes('word');
        }
      `},
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "preferStringIncludes",
					Line:      3,
					Column:    11,
				},
			},
		},
		// Element access as argument - no parens needed
		{
			Code: `
        function f(arr: string[]): void {
          /word/.test(arr[0]);
        }
      `,
			Output: []string{`
        function f(arr: string[]): void {
          arr[0].includes('word');
        }
      `},
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "preferStringIncludes",
					Line:      3,
					Column:    11,
				},
			},
		},
		{
			Code: `
        function f(a: string): void {
          /a\\b\.c/.test(a);
        }
      `,
			Output: []string{`
        function f(a: string): void {
          a.includes('a\\b.c');
        }
      `},
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "preferStringIncludes",
				},
			},
		},
		{
			Code:   `function f(a: string) { /a\\b\'c/.test(a); }`,
			Output: []string{`function f(a: string) { a.includes('a\\b\'c'); }`},
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "preferStringIncludes"}},
		},
		{
			Code:   `function f(a: string) { /a\\b\\'c/.test(a); }`,
			Output: []string{`function f(a: string) { a.includes('a\\b\\\'c'); }`},
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "preferStringIncludes"}},
		},
		{
			Code:   `function f(a: string) { /a\\b\1/.test(a); }`,
			Output: []string{`function f(a: string) { a.includes('a\\b\u0001'); }`},
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "preferStringIncludes"}},
		},
		{
			Code:   `function f(a: string) { /a\\b\8/.test(a); }`,
			Output: []string{`function f(a: string) { a.includes('a\\b8'); }`},
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "preferStringIncludes"}},
		},
		{
			Code:   `function f(a: string) { /a\\b\377/.test(a); }`,
			Output: []string{`function f(a: string) { a.includes('a\\bÿ'); }`},
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "preferStringIncludes"}},
		},
		{
			Code:   `function f(a: string) { /a\\b\400/.test(a); }`,
			Output: []string{`function f(a: string) { a.includes('a\\b 0'); }`},
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "preferStringIncludes"}},
		},
		{
			Code:   `function f(a: string) { /a\\b\08/.test(a); }`,
			Output: []string{`function f(a: string) { a.includes('a\\b\u00008'); }`},
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "preferStringIncludes"}},
		},
		{
			Code:   `function f(a: string) { const p = new RegExp('a\\\\b\n'); p.test(a); }`,
			Output: []string{`function f(a: string) { const p = new RegExp('a\\\\b\n'); a.includes('a\\b\n'); }`},
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "preferStringIncludes"}},
		},
		{
			Code:   `function f(a: string) { const p = new RegExp('a\\\\b\uD800'); p.test(a); }`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "preferStringIncludes"}},
		},
		{
			Code: `
        const xs: number[] = [NaN];
        xs.indexOf(NaN) !== -1;

        const ys: (string | undefined)[] = [, 'a'];
        ys.indexOf(undefined) !== -1;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "preferIncludes",
					Line:      3,
					Column:    9,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "preferIncludesSuggestion",
							Output: `
        const xs: number[] = [NaN];
        xs.includes(NaN);

        const ys: (string | undefined)[] = [, 'a'];
        ys.indexOf(undefined) !== -1;
      `,
						},
					},
				},
				{
					MessageId: "preferIncludes",
					Line:      6,
					Column:    9,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "preferIncludesSuggestion",
							Output: `
        const xs: number[] = [NaN];
        xs.indexOf(NaN) !== -1;

        const ys: (string | undefined)[] = [, 'a'];
        ys.includes(undefined);
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        type Id = string & { __brand: 'Id' };
        function f<T extends string>(a: 'foo' | 'bar', b: Id, c: T): void {
          a.indexOf('o') !== -1;
          b.indexOf('x') === -1;
          c.indexOf('y') >= 0;
        }
      `,
			Output: []string{`
        type Id = string & { __brand: 'Id' };
        function f<T extends string>(a: 'foo' | 'bar', b: Id, c: T): void {
          a.includes('o');
          !b.includes('x');
          c.includes('y');
        }
      `},
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "preferIncludes", Line: 4, Column: 11},
				{MessageId: "preferIncludes", Line: 5, Column: 11},
				{MessageId: "preferIncludes", Line: 6, Column: 11},
			},
		},
		{
			Code: `
        let re = /abc/;
        export const found = re.test('xyz');
      `,
			Output: []string{`
        let re = /abc/;
        export const found = 'xyz'.includes('abc');
      `},
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "preferStringIncludes", Line: 3, Column: 30},
			},
		},
	})
}
