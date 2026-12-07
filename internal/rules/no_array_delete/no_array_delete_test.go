package no_array_delete

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestNoArrayDelete(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.minimal.json", t, &NoArrayDeleteRule, []rule_tester.ValidTestCase{
		{Code: `
      declare const obj: { a: 1; b: 2 };
      delete obj.a;
    `},
		{Code: `
      declare const obj: { a: 1; b: 2 };
      delete obj['a'];
    `},
		{Code: `
      declare const arr: { a: 1; b: 2 }[][][][];
      delete arr[0][0][0][0].a;
    `},
		{Code: `
      declare const maybeArray: any;
      delete maybeArray[0];
    `},
		{Code: `
      declare const maybeArray: unknown;
      delete maybeArray[0];
    `},
		{Code: `
      declare function getObject<T extends { a: 1; b: 2 }>(): T;
      delete getObject().a;
    `},
		{Code: `
      declare function getObject<T extends number>(): { a: T; b: 2 };
      delete getObject().a;
    `},
		{Code: `
      declare const test: never;
      delete test[0];
    `},
		{Code: `
      delete console.log();
    `},
		{Code: `
      declare const a: number[] & { foo?: string };
      delete a['foo'];
    `},
		{Code: `
      declare const a: number[] & { foo?: string; bar?: number };
      declare const k: 'foo' | 'bar';
      delete a[k];
    `},
		{Code: `
      declare const sym: unique symbol;
      declare const a: number[] & { [sym]?: string };
      delete a[sym];
    `},
		{Code: `
      declare const a: number[] & { '01'?: string; '-1'?: string; '4294967295'?: string };
      delete a['01'];
      delete a['-1'];
      delete a['4294967295'];
    `},
		{Code: `
      declare const a: [number, string] & { foo?: string };
      delete a['foo'];
    `},
		{Code: `
      declare const a: (number[] & { foo?: string }) | (string[] & { foo?: number });
      delete a['foo'];
    `},
		{Code: `
      declare const a: number[] & Record<` + "`meta_${number}`" + `, string>;
      declare const k: ` + "`meta_${number}`" + `;
      delete a[k];
    `},
		{Code: `
      declare const a: number[] & { foo?: string };
      declare const k: number | 'foo';
      if (k === 'foo') {
        delete a[k];
      }
    `},
		{Code: `
      declare const a1: (number[] & { tag: 1 }) | { tag: 2 };
      delete a1[0];
      declare const a2: (number[] | { tag: 2 }) & { tag: 1 };
      delete a2[0];
    `},
		{Code: `
      function deleteOwn<K extends 'foo' | 'bar'>(a: number[] & { foo?: string; bar?: number }, k: K) {
        delete a[k];
      }
    `},
		{Code: `
      declare const a: number[] & { ''?: string; '10000000000'?: string; '18446744073709551616'?: string };
      delete a[''];
      delete a['10000000000'];
      delete a['18446744073709551616'];
    `},
		{Code: `
      declare const a: number[] & { foo?: string };
      declare const k: 'foo' & { __brand: 1 };
      delete a[k];
    `},
		{Code: `
      enum Keys {
        Foo = 'foo',
        Bar = 'bar',
      }
      declare const a: number[] & { foo?: string; bar?: string };
      declare const k: Keys;
      delete a[k];
    `},
		{Code: `
      declare const sym: symbol;
      declare const a: number[] & { [k: symbol]: string };
      delete a[sym];
    `},
		{Code: `
      declare const a: number[] & Record<string, string>;
      declare const k1: ` + "`00${string}`" + `;
      declare const k2: ` + "`0${number}`" + `;
      declare const k3: ` + "`0${bigint}`" + `;
      declare const k4: ` + "`0${string}1`" + `;
      declare const k5: ` + "`${number}-${number}`" + `;
      declare const k6: ` + "`12345678901${string}`" + `;
      declare const k7: ` + "`4294967295${string}`" + `;
      delete a[k1];
      delete a[k2];
      delete a[k3];
      delete a[k4];
      delete a[k5];
      delete a[k6];
      delete a[k7];
    `},
		{Code: `
      declare const a: number[] & Record<any, any>;
      declare const kNever: never;
      declare const kBool: boolean;
      declare const kNull: null | undefined;
      declare const kVoid: void;
      delete a[kNever];
      delete a[kBool];
      delete a[kNull];
      delete a[kVoid];
    `},
		{Code: `
      declare const a: number[];
      delete a[-1n];
      delete a[4294967295n];
    `},
		{Code: `
      declare const a1: number[] | Record<string, number>;
      delete a1[0];
      declare const a2: number[] | undefined;
      delete a2?.[0];
    `},
		{Code: `
      declare const a: readonly number[] & { foo?: string };
      delete a['foo'];
    `},
		{Code: `
      function deleteMapped<K extends 'foo' | 'bar'>(
        a: number[] & { foo?: string; bar?: string; FOO?: string; BAR?: string },
        k1: Uppercase<K>,
        k2: ` + "`${K}`" + `,
        k3: keyof { foo?: string; bar?: string },
      ) {
        delete a[k1];
        delete a[k2];
        delete a[k3];
      }
    `},
		{Code: `
      function deleteMaybeArray<T extends number[], U>(a: T | U) {
        delete a[0];
      }
    `},
	}, []rule_tester.InvalidTestCase{
		{
			Code: `
        declare const arr: number[];
        delete arr[0];
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      3,
					Column:    9,
					EndColumn: 15,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        declare const arr: number[];
         arr.splice(0, 1);
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        declare const arr: number[];
        declare const key: number;
        delete arr[key];
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      4,
					Column:    9,
					EndColumn: 15,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        declare const arr: number[];
        declare const key: number;
         arr.splice(key, 1);
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        declare const arr: number[];

        enum Keys {
          A,
          B,
        }

        delete arr[Keys.A];
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      9,
					Column:    9,
					EndColumn: 15,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        declare const arr: number[];

        enum Keys {
          A,
          B,
        }

         arr.splice(Keys.A, 1);
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        declare const arr: number[];
        declare function doWork(): void;
        delete arr[(doWork(), 1)];
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      4,
					Column:    9,
					EndColumn: 15,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        declare const arr: number[];
        declare function doWork(): void;
         arr.splice((doWork(), 1), 1);
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        declare const arr: Array<number>;
        delete arr[0];
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      3,
					Column:    9,
					EndColumn: 15,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        declare const arr: Array<number>;
         arr.splice(0, 1);
      `,
						},
					},
				},
			},
		},
		{
			Code: "delete [1, 2, 3][0];",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      1,
					Column:    1,
					EndColumn: 7,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output:    " [1, 2, 3].splice(0, 1);",
						},
					},
				},
			},
		},
		{
			Code: `
        declare const arr: unknown[];
        delete arr[Math.random() ? 0 : 1];
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      3,
					Column:    9,
					EndColumn: 15,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        declare const arr: unknown[];
         arr.splice(Math.random() ? 0 : 1, 1);
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        declare const arr: number[] | string[] | boolean[];
        delete arr[0];
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      3,
					Column:    9,
					EndColumn: 15,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        declare const arr: number[] | string[] | boolean[];
         arr.splice(0, 1);
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        declare const arr: number[] & unknown;
        delete arr[0];
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      3,
					Column:    9,
					EndColumn: 15,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        declare const arr: number[] & unknown;
         arr.splice(0, 1);
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        declare const arr: (number | string)[];
        delete arr[0];
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      3,
					Column:    9,
					EndColumn: 15,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        declare const arr: (number | string)[];
         arr.splice(0, 1);
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        declare const obj: { a: { b: { c: number[] } } };
        delete obj.a.b.c[0];
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      3,
					Column:    9,
					EndColumn: 15,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        declare const obj: { a: { b: { c: number[] } } };
         obj.a.b.c.splice(0, 1);
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        declare function getArray<T extends number[]>(): T;
        delete getArray()[0];
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      3,
					Column:    9,
					EndColumn: 15,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        declare function getArray<T extends number[]>(): T;
         getArray().splice(0, 1);
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        declare function getArray<T extends number>(): T[];
        delete getArray()[0];
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      3,
					Column:    9,
					EndColumn: 15,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        declare function getArray<T extends number>(): T[];
         getArray().splice(0, 1);
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        function deleteFromArray(a: number[]) {
          delete a[0];
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      3,
					Column:    11,
					EndColumn: 17,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        function deleteFromArray(a: number[]) {
           a.splice(0, 1);
        }
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        function deleteFromArray<T extends number>(a: T[]) {
          delete a[0];
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      3,
					Column:    11,
					EndColumn: 17,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        function deleteFromArray<T extends number>(a: T[]) {
           a.splice(0, 1);
        }
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        function deleteFromArray<T extends number[]>(a: T) {
          delete a[0];
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      3,
					Column:    11,
					EndColumn: 17,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        function deleteFromArray<T extends number[]>(a: T) {
           a.splice(0, 1);
        }
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        declare const tuple: [number, string];
        delete tuple[0];
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      3,
					Column:    9,
					EndColumn: 15,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        declare const tuple: [number, string];
         tuple.splice(0, 1);
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        declare const a: number[];
        declare const b: number;

        delete [...a, ...a][b];
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        declare const a: number[];
        declare const b: number;

         [...a, ...a].splice(b, 1);
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        declare const a: number[];
        declare const b: number;

        // before expression
        delete /** multi
        line */ a[((
        // single-line
        b /* inline */ /* another-inline */ )
        ) /* another-one */ ] /* before semicolon */; /* after semicolon */
        // after expression
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        declare const a: number[];
        declare const b: number;

        // before expression
         /** multi
        line */ a.splice(((
        // single-line
        b /* inline */ /* another-inline */ )
        ) /* another-one */ , 1) /* before semicolon */; /* after semicolon */
        // after expression
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        declare const a: number[];
        declare const b: number;

        delete ((a[((b))]));
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        declare const a: number[];
        declare const b: number;

         ((a.splice(((b)), 1)));
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        declare const a: number[];
        declare const b: number;

        delete a[(b + 1) * (b + 2)];
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        declare const a: number[];
        declare const b: number;

         a.splice((b + 1) * (b + 2), 1);
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        declare const arr: string & Array<number>;
        delete arr[0];
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      3,
					Column:    9,
					EndColumn: 15,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        declare const arr: string & Array<number>;
         arr.splice(0, 1);
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        declare const arr: number[];
        delete arr?.[0];
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      3,
					Column:    9,
					EndColumn: 15,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        declare const arr: number[];
         arr?.splice(0, 1);
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        declare const arr: number[];
        delete arr?. /* comment */ [0];
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      3,
					Column:    9,
					EndColumn: 15,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        declare const arr: number[];
         arr?. /* comment */ splice(0, 1);
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        declare const arr: number[];
        delete arr?.['0'];
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      3,
					Column:    9,
					EndColumn: 15,
				},
			},
		},
		{
			Code: `
        declare const arr: number[];
        declare function getIdx(): number;
        delete arr[getIdx(), 0];
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      4,
					Column:    9,
					EndColumn: 15,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        declare const arr: number[];
        declare function getIdx(): number;
         arr.splice((getIdx(), 0), 1);
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        declare const arr: number[];
        declare function doWork(): void;
        delete arr[doWork(), 0];
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      4,
					Column:    9,
					EndColumn: 15,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        declare const arr: number[];
        declare function doWork(): void;
         arr.splice((doWork(), 0), 1);
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        declare const arr: number[];
        declare function getIdx(): number;
        delete arr?.[getIdx(), 0];
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      4,
					Column:    9,
					EndColumn: 15,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        declare const arr: number[];
        declare function getIdx(): number;
         arr?.splice((getIdx(), 0), 1);
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        declare const arr: number[];
        const x = 1
        delete (arr[0])
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      4,
					Column:    9,
					EndColumn: 15,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        declare const arr: number[];
        const x = 1
        ; (arr.splice(0, 1))
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        const x = 1
        delete [1, 2, 3][0]
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      3,
					Column:    9,
					EndColumn: 15,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        const x = 1
        ; [1, 2, 3].splice(0, 1)
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        declare const cond: boolean;
        declare const arr: number[];
        if (cond)
          delete (arr[0])
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      5,
					Column:    11,
					EndColumn: 17,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        declare const cond: boolean;
        declare const arr: number[];
        if (cond)
           (arr.splice(0, 1))
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        declare const arr: number[];
        delete { a: arr }.a[0];
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      3,
					Column:    9,
					EndColumn: 15,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        declare const arr: number[];
         ({ a: arr }.a.splice(0, 1));
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        declare const arr: number[];
        const x = 1
        delete { a: arr }.a[0]
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      4,
					Column:    9,
					EndColumn: 15,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        declare const arr: number[];
        const x = 1
        ; ({ a: arr }.a.splice(0, 1))
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        declare const arr: number[];
        const fn = () => delete { a: arr }.a[0];
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      3,
					Column:    26,
					EndColumn: 32,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        declare const arr: number[];
        const fn = () =>  ({ a: arr }.a.splice(0, 1));
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        declare const a1: (number[] & { tag: 1 }) | (string[] & { tag: 2 });
        delete a1[0];
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      3,
					Column:    9,
					EndColumn: 15,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        declare const a1: (number[] & { tag: 1 }) | (string[] & { tag: 2 });
         a1.splice(0, 1);
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        declare const a2: (number[] | string[]) & { tag: 1 };
        delete a2[0];
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      3,
					Column:    9,
					EndColumn: 15,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        declare const a2: (number[] | string[]) & { tag: 1 };
         a2.splice(0, 1);
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        function deleteNested<T extends number[], U extends string[]>(
          a1: (T & { tag: 1 }) | (U & { tag: 2 }),
          a2: (T | U) & { tag: 1 },
        ) {
          delete a1[0];
          delete a2[0];
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      6,
					Column:    11,
					EndColumn: 17,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        function deleteNested<T extends number[], U extends string[]>(
          a1: (T & { tag: 1 }) | (U & { tag: 2 }),
          a2: (T | U) & { tag: 1 },
        ) {
           a1.splice(0, 1);
          delete a2[0];
        }
      `,
						},
					},
				},
				{
					MessageId: "noArrayDelete",
					Line:      7,
					Column:    11,
					EndColumn: 17,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        function deleteNested<T extends number[], U extends string[]>(
          a1: (T & { tag: 1 }) | (U & { tag: 2 }),
          a2: (T | U) & { tag: 1 },
        ) {
          delete a1[0];
           a2.splice(0, 1);
        }
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        declare const a: number[] & { foo?: string };
        declare const i: number;
        delete a[0];
        delete a[i];
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      4,
					Column:    9,
					EndColumn: 15,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        declare const a: number[] & { foo?: string };
        declare const i: number;
         a.splice(0, 1);
        delete a[i];
      `,
						},
					},
				},
				{
					MessageId: "noArrayDelete",
					Line:      5,
					Column:    9,
					EndColumn: 15,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        declare const a: number[] & { foo?: string };
        declare const i: number;
        delete a[0];
         a.splice(i, 1);
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        declare const a: [number, string] & { foo?: string };
        delete a[0];
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      3,
					Column:    9,
					EndColumn: 15,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        declare const a: [number, string] & { foo?: string };
         a.splice(0, 1);
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        declare const a: number[] & { foo?: string };
        delete a['0'];
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      3,
					Column:    9,
					EndColumn: 15,
				},
			},
		},
		{
			Code: `
        declare const a: number[] & { foo?: string };
        declare const k: 0 | 'foo';
        delete a[k];
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      4,
					Column:    9,
					EndColumn: 15,
				},
			},
		},
		{
			Code: `
        declare const a: number[] & { foo?: string };
        declare const anyKey: any;
        delete a[anyKey];
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      4,
					Column:    9,
					EndColumn: 15,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        declare const a: number[] & { foo?: string };
        declare const anyKey: any;
         a.splice(anyKey, 1);
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        declare const a: number[] & { foo?: string };
        declare const k: ` + "`${number}`" + `;
        delete a[k];
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      4,
					Column:    9,
					EndColumn: 15,
				},
			},
		},
		{
			Code: `
        declare const arr: number[];
        declare function sideEffect(): number;
        delete arr?.[(sideEffect(), 0)];
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      4,
					Column:    9,
					EndColumn: 15,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        declare const arr: number[];
        declare function sideEffect(): number;
         arr?.splice((sideEffect(), 0), 1);
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        declare const arr: number[];
        const x = 1
        delete (arr?.[0])
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      4,
					Column:    9,
					EndColumn: 15,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        declare const arr: number[];
        const x = 1
        ; (arr?.splice(0, 1))
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        declare const obj: { arr: number[] };
        delete obj?.arr?.[0];
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      3,
					Column:    9,
					EndColumn: 15,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        declare const obj: { arr: number[] };
         obj?.arr?.splice(0, 1);
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        declare const a: number[] | null;
        declare const b: number[];
        const x = 1
        delete (a ?? b)?.[0]
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      5,
					Column:    9,
					EndColumn: 15,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        declare const a: number[] | null;
        declare const b: number[];
        const x = 1
        ; (a ?? b)?.splice(0, 1)
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        declare const arr: number[];
        delete /* c1 */ arr /* c2 */ [ /* c3 */ 0 /* c4 */ ];
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      3,
					Column:    9,
					EndColumn: 15,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        declare const arr: number[];
         /* c1 */ arr /* c2 */ .splice( /* c3 */ 0 /* c4 */ , 1);
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        declare const arr: number[];
        delete /* c1 */ arr /* c2 */ ?. /* c3 */ [ /* c4 */ 0 /* c5 */ ];
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      3,
					Column:    9,
					EndColumn: 15,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        declare const arr: number[];
         /* c1 */ arr /* c2 */ ?. /* c3 */ splice( /* c4 */ 0 /* c5 */ , 1);
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        declare function sideEffect(): void;
        declare const arr: number[];
        delete (sideEffect(), arr)[0];
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      4,
					Column:    9,
					EndColumn: 15,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        declare function sideEffect(): void;
        declare const arr: number[];
         (sideEffect(), arr).splice(0, 1);
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        declare const cond: boolean;
        declare function foo(): void;
        declare const arr: number[];
        if (cond) foo()
        delete (arr[0])
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      6,
					Column:    9,
					EndColumn: 15,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        declare const cond: boolean;
        declare function foo(): void;
        declare const arr: number[];
        if (cond) foo()
        ; (arr.splice(0, 1))
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        declare const cond: boolean;
        declare function foo(): void;
        declare const arr: number[];
        if (cond) foo()
        else delete (arr[0])
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      6,
					Column:    14,
					EndColumn: 20,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        declare const cond: boolean;
        declare function foo(): void;
        declare const arr: number[];
        if (cond) foo()
        else  (arr.splice(0, 1))
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        declare function foo(value: unknown): void;
        declare const arr: number[];
        const x = 1
        foo(delete (arr[0]))
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      5,
					Column:    13,
					EndColumn: 19,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        declare function foo(value: unknown): void;
        declare const arr: number[];
        const x = 1
        foo( (arr.splice(0, 1)))
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        const x = 1
        delete /a/.source.split('')[0]
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      3,
					Column:    9,
					EndColumn: 15,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        const x = 1
        ; /a/.source.split('').splice(0, 1)
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        const x = 1
        delete /=a/.source.split('')[0]
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      3,
					Column:    9,
					EndColumn: 15,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        const x = 1
        ; /=a/.source.split('').splice(0, 1)
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        declare const tag: any;
        const x = tag
        delete ` + "`hello`" + `.split('')[0]
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      4,
					Column:    9,
					EndColumn: 15,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        declare const tag: any;
        const x = tag
        ; ` + "`hello`" + `.split('').splice(0, 1)
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        declare const tag: any;
        declare const s: string;
        const x = tag
        delete ` + "`${s}`" + `.split('')[0]
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      5,
					Column:    9,
					EndColumn: 15,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        declare const tag: any;
        declare const s: string;
        const x = tag
        ; ` + "`${s}`" + `.split('').splice(0, 1)
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        const fn = () => delete ({ a: [1] }.a[0]);
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      2,
					Column:    26,
					EndColumn: 32,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        const fn = () =>  ({ a: [1] }.a.splice(0, 1));
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        delete ({ a: [1] }.a[0]);
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      2,
					Column:    9,
					EndColumn: 15,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
         ({ a: [1] }.a.splice(0, 1));
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        delete class { static arr = [1]; }.arr[0];
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      2,
					Column:    9,
					EndColumn: 15,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
         (class { static arr = [1]; }.arr.splice(0, 1));
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        export {};
        declare global {
          interface Function {
            arr: number[];
          }
        }
        delete async function () {}.arr[0];
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      8,
					Column:    9,
					EndColumn: 15,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        export {};
        declare global {
          interface Function {
            arr: number[];
          }
        }
        ; (async function () {}.arr.splice(0, 1));
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        export default delete class { static arr = [1]; }.arr[0];
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      2,
					Column:    24,
					EndColumn: 30,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        export default  (class { static arr = [1]; }.arr.splice(0, 1));
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        export {};
        declare global {
          interface Function {
            arr: number[];
          }
        }
        export default delete function () {}.arr[0];
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      8,
					Column:    24,
					EndColumn: 30,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        export {};
        declare global {
          interface Function {
            arr: number[];
          }
        }
        export default  (function () {}.arr.splice(0, 1));
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        export default delete { a: [1] }.a[0];
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      2,
					Column:    24,
					EndColumn: 30,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        export default  { a: [1] }.a.splice(0, 1);
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        const x = delete class { static arr = [1]; }.arr[0];
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      2,
					Column:    19,
					EndColumn: 25,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        const x =  class { static arr = [1]; }.arr.splice(0, 1);
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        function f(arr: number[]) {
          throw delete
            arr[0];
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      3,
					Column:    17,
					EndColumn: 23,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        function f(arr: number[]) {
          throw (
            arr.splice(0, 1));
        }
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        function f(arr: number[]) {
          return delete
            arr[0];
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      3,
					Column:    18,
					EndColumn: 24,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        function f(arr: number[]) {
          return (
            arr.splice(0, 1));
        }
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        function* f(arr: number[]) {
          yield delete
            arr[0];
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      3,
					Column:    17,
					EndColumn: 23,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        function* f(arr: number[]) {
          yield (
            arr.splice(0, 1));
        }
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        function f(arr: number[]) {
          return delete
            (arr[0]);
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      3,
					Column:    18,
					EndColumn: 24,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        function f(arr: number[]) {
          return (
            (arr.splice(0, 1)));
        }
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        function f(arr: number[]) {
          return delete arr[0];
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      3,
					Column:    18,
					EndColumn: 24,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        function f(arr: number[]) {
          return  arr.splice(0, 1);
        }
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        function f(arr: number[]) {
          return (delete
            arr[0]);
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      3,
					Column:    19,
					EndColumn: 25,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        function f(arr: number[]) {
          return (
            arr.splice(0, 1));
        }
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        declare const a: readonly number[];
        delete a[0];
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      3,
					Column:    9,
					EndColumn: 15,
				},
			},
		},
		{
			Code: `
        declare const a: readonly number[] & { [n: number]: number };
        delete a[0];
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      3,
					Column:    9,
					EndColumn: 15,
				},
			},
		},
		{
			Code: `
        declare const a: readonly number[] & { [n: number]: number; splice: number };
        delete a[0];
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      3,
					Column:    9,
					EndColumn: 15,
				},
			},
		},
		{
			Code: `
        declare const a: number[] | readonly string[];
        delete a[0];
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      3,
					Column:    9,
					EndColumn: 15,
				},
			},
		},
		{
			Code: `
        function deleteConstrained<T extends number[] & { tag: 1 }, U extends number[] | string[]>(a: T, b: U) {
          delete a[0];
          delete b[0];
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      3,
					Column:    11,
					EndColumn: 17,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        function deleteConstrained<T extends number[] & { tag: 1 }, U extends number[] | string[]>(a: T, b: U) {
           a.splice(0, 1);
          delete b[0];
        }
      `,
						},
					},
				},
				{
					MessageId: "noArrayDelete",
					Line:      4,
					Column:    11,
					EndColumn: 17,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        function deleteConstrained<T extends number[] & { tag: 1 }, U extends number[] | string[]>(a: T, b: U) {
          delete a[0];
           b.splice(0, 1);
        }
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        declare const a: number[] & { '4294967294'?: string };
        delete a['4294967294'];
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      3,
					Column:    9,
					EndColumn: 15,
				},
			},
		},
		{
			Code: `
        declare const a: number[] & Record<string, unknown>;
        declare const k: string;
        delete a[k];
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      4,
					Column:    9,
					EndColumn: 15,
				},
			},
		},
		{
			Code: `
        declare const a: number[];
        declare const k: number & { __brand: 1 };
        delete a[k];
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      4,
					Column:    9,
					EndColumn: 15,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "useSplice",
							Output: `
        declare const a: number[];
        declare const k: number & { __brand: 1 };
         a.splice(k, 1);
      `,
						},
					},
				},
			},
		},
		{
			Code: `
        declare const a: number[] & Record<string, unknown>;
        declare const k: '0' & { __brand: 1 };
        delete a[k];
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      4,
					Column:    9,
					EndColumn: 15,
				},
			},
		},
		{
			Code: `
        declare const a: number[] & Record<string, string>;
        declare const k1: ` + "`0${string}`" + `;
        declare const k2: ` + "`4294967294${string}`" + `;
        delete a[k1];
        delete a[k2];
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      5,
					Column:    9,
					EndColumn: 15,
				},
				{
					MessageId: "noArrayDelete",
					Line:      6,
					Column:    9,
					EndColumn: 15,
				},
			},
		},
		{
			Code: `
        enum Keys {
          Zero = '0',
        }
        declare const a: number[] & Record<string, unknown>;
        delete a[Keys.Zero];
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      6,
					Column:    9,
					EndColumn: 15,
				},
			},
		},
		{
			Code: `
        declare const a: number[];
        delete a[0n];
        delete a[4294967294n];
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noArrayDelete",
					Line:      3,
					Column:    9,
					EndColumn: 15,
				},
				{
					MessageId: "noArrayDelete",
					Line:      4,
					Column:    9,
					EndColumn: 15,
				},
			},
		},
	})
}
