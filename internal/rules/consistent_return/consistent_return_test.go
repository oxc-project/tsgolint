package consistent_return

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestConsistentReturnRule(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.minimal.json", t, &ConsistentReturnRule, []rule_tester.ValidTestCase{
		{Code: `
      function foo() {
        return;
      }
    `},
		{Code: `
      const foo = (flag: boolean) => {
        if (flag) return true;
        return false;
      };
    `},
		{Code: `
      class A {
        foo() {
          if (a) return true;
          return false;
        }
      }
    `},
		{Code: `
        const foo = (flag: boolean) => {
          if (flag) return;
          else return undefined;
        };
      `, Options: rule_tester.OptionsFromJSON[ConsistentReturnOptions](`{"treatUndefinedAsUnspecified":true}`)},
		{Code: `
      declare function bar(): void;
      function foo(flag: boolean): void {
        if (flag) {
          return bar();
        }
        return;
      }
    `},
		{Code: `
      declare function bar(): void;
      const foo = (flag: boolean): void => {
        if (flag) {
          return;
        }
        return bar();
      };
    `},
		{Code: `
      function foo(flag?: boolean): number | void {
        if (flag) {
          return 42;
        }
        return;
      }
    `},
		{Code: `
      function foo(): boolean;
      function foo(flag: boolean): void;
      function foo(flag?: boolean): boolean | void {
        if (flag) {
          return;
        }
        return true;
      }
    `},
		{Code: `
      class Foo {
        baz(): void {}
        bar(flag: boolean): void {
          if (flag) return baz();
          return;
        }
      }
    `},
		{Code: `
      declare function bar(): void;
      function foo(flag: boolean): void {
        function fn(): string {
          return '1';
        }
        if (flag) {
          return bar();
        }
        return;
      }
    `},
		{Code: `
      class Foo {
        foo(flag: boolean): void {
          const bar = (): void => {
            if (flag) return;
            return this.foo();
          };
          if (flag) {
            return this.bar();
          }
          return;
        }
      }
    `},
		{Code: `
      declare function bar(): void;
      async function foo(flag?: boolean): Promise<void> {
        if (flag) {
          return bar();
        }
        return;
      }
    `},
		{Code: `
      declare function bar(): Promise<void>;
      async function foo(flag?: boolean): Promise<ReturnType<typeof bar>> {
        if (flag) {
          return bar();
        }
        return;
      }
    `},
		{Code: `
      async function foo(flag?: boolean): Promise<Promise<void | undefined>> {
        if (flag) {
          return undefined;
        }
        return;
      }
    `},
		{Code: `
      type PromiseVoidNumber = Promise<void | number>;
      async function foo(flag?: boolean): PromiseVoidNumber {
        if (flag) {
          return 42;
        }
        return;
      }
    `},
		{Code: `
      class Foo {
        baz(): void {}
        async bar(flag: boolean): Promise<void> {
          if (flag) return baz();
          return;
        }
      }
    `},
		{Code: `
        declare const undef: undefined;
        function foo(flag: boolean) {
          if (flag) {
            return undef;
          }
          return 'foo';
        }
      `, Options: rule_tester.OptionsFromJSON[ConsistentReturnOptions](`{"treatUndefinedAsUnspecified":false}`)},
		{Code: `
        function foo(flag: boolean): undefined {
          if (flag) {
            return undefined;
          }
          return;
        }
      `, Options: rule_tester.OptionsFromJSON[ConsistentReturnOptions](`{"treatUndefinedAsUnspecified":true}`)},
		{Code: `
        declare const undef: undefined;
        function foo(flag: boolean): undefined {
          if (flag) {
            return undef;
          }
          return;
        }
      `, Options: rule_tester.OptionsFromJSON[ConsistentReturnOptions](`{"treatUndefinedAsUnspecified":true}`)},
		{Code: `
        function foo(flag: boolean, undefined: number) {
          if (flag) {
            return;
          }
          return (undefined);
        }
      `, Options: rule_tester.OptionsFromJSON[ConsistentReturnOptions](`{"treatUndefinedAsUnspecified":true}`)},
		{Code: `
        function Factory(flag: boolean) {
          if (flag) {
            return {};
          }
        }
        class Foo {
          constructor(flag: boolean) {
            if (flag) {
              return {};
            }
          }
        }
      `},
	}, []rule_tester.InvalidTestCase{
		{
			Code: `
        function foo(flag: boolean): any {
          if (flag) return true;
          else return;
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "missingReturnValue",
					Line:      4,
					Column:    16,
					EndLine:   4,
					EndColumn: 23,
				},
			},
		},
		{
			Code: `
        function bar(): undefined {}
        function foo(flag: boolean): undefined {
          if (flag) return bar();
          return;
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "missingReturnValue",
					Line:      5,
					Column:    11,
					EndLine:   5,
					EndColumn: 18,
				},
			},
		},
		{
			Code: `
        function foo(flag: boolean) {
          if (flag) {
            return 1;
          }
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "missingReturn",
					Line:      2,
					Column:    18,
					EndLine:   2,
					EndColumn: 21,
				},
			},
		},
		{
			Code: `
        declare function foo(): void;
        function bar(flag: boolean): undefined {
          function baz(): undefined {
            if (flag) return;
            return undefined;
          }
          if (flag) return baz();
          return;
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unexpectedReturnValue",
					Line:      6,
					Column:    13,
					EndLine:   6,
					EndColumn: 30,
				},
				{
					MessageId: "missingReturnValue",
					Line:      9,
					Column:    11,
					EndLine:   9,
					EndColumn: 18,
				},
			},
		},
		{
			Code: `
        function foo(flag: boolean): Promise<void> {
          if (flag) return Promise.resolve(void 0);
          else return;
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "missingReturnValue",
					Line:      4,
					Column:    16,
					EndLine:   4,
					EndColumn: 23,
				},
			},
		},
		{
			Code: `
        async function foo(flag: boolean): Promise<string> {
          if (flag) return;
          else return 'value';
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unexpectedReturnValue",
					Line:      4,
					Column:    16,
					EndLine:   4,
					EndColumn: 31,
				},
			},
		},
		{
			Code: `
        async function foo(flag: boolean): Promise<string | undefined> {
          if (flag) return 'value';
          else return;
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "missingReturnValue",
					Line:      4,
					Column:    16,
					EndLine:   4,
					EndColumn: 23,
				},
			},
		},
		{
			Code: `
        async function foo(flag: boolean) {
          if (flag) return;
          return 1;
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unexpectedReturnValue",
					Line:      4,
					Column:    11,
					EndLine:   4,
					EndColumn: 20,
				},
			},
		},
		{
			Code: `
        function foo(flag: boolean): Promise<string | undefined> {
          if (flag) return;
          else return 'value';
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unexpectedReturnValue",
					Line:      4,
					Column:    16,
					EndLine:   4,
					EndColumn: 31,
				},
			},
		},
		{
			Code: `
        declare function bar(): Promise<void>;
        function foo(flag?: boolean): Promise<void> {
          if (flag) {
            return bar();
          }
          return;
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "missingReturnValue",
					Line:      7,
					Column:    11,
					EndLine:   7,
					EndColumn: 18,
				},
			},
		},
		{
			Code: `
        function foo(flag: boolean): undefined | boolean {
          if (flag) {
            return undefined;
          }
          return true;
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unexpectedReturnValue",
					Line:      6,
					Column:    11,
					EndLine:   6,
					EndColumn: 23,
				},
			},
			Options: rule_tester.OptionsFromJSON[ConsistentReturnOptions](`{"treatUndefinedAsUnspecified":true}`),
		},
		{
			Code: `
        declare const undefOrNum: undefined | number;
        function foo(flag: boolean) {
          if (flag) {
            return;
          }
          return undefOrNum;
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "unexpectedReturnValue",
					Line:      7,
					Column:    11,
					EndLine:   7,
					EndColumn: 29,
				},
			},
			Options: rule_tester.OptionsFromJSON[ConsistentReturnOptions](`{"treatUndefinedAsUnspecified":true}`),
		},
		{
			Code: `
        async function foo(flag: boolean): Promise<Promise<void> | number> {
          if (flag) {
            return 1;
          }
          return;
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "missingReturnValue",
					Line:      6,
					Column:    11,
					EndLine:   6,
					EndColumn: 18,
				},
			},
		},
		{
			Code: `
        function foo(a: boolean, b: boolean) {
          if (a) return 1;
          if (b) return;
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "missingReturnValue",
					Line:      4,
					Column:    18,
					EndLine:   4,
					EndColumn: 25,
				},
				{
					MessageId: "missingReturn",
					Line:      2,
					Column:    18,
					EndLine:   2,
					EndColumn: 21,
				},
			},
		},
		{
			Code: `
        const pick = (
          flag: boolean
        ) => {
          if (flag) return 1;
        };
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "missingReturn",
					Line:      4,
					Column:    11,
					EndLine:   4,
					EndColumn: 13,
				},
			},
		},
		{
			Code: `
        class Foo {
          method(flag: boolean) {
            if (flag) return 1;
          }
          get value() {
            if (Math.random()) return 1;
          }
        }
        const obj = {
          get value() {
            if (Math.random()) return 1;
          },
        };
        export default function (flag: boolean) {
          if (flag) return 1;
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "missingReturn", Line: 3, Column: 11, EndLine: 3, EndColumn: 17},
				{MessageId: "missingReturn", Line: 6, Column: 15, EndLine: 6, EndColumn: 20},
				{MessageId: "missingReturn", Line: 11, Column: 20, EndLine: 11, EndColumn: 21},
				{MessageId: "missingReturn", Line: 15, Column: 24, EndLine: 15, EndColumn: 32},
			},
		},
		{
			Code: `
        function foo(flag?: boolean): number | void {
          if (flag) {
            return 42;
          }
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "missingReturn",
					Line:      2,
					Column:    18,
					EndLine:   2,
					EndColumn: 21,
				},
			},
		},
	})
}
