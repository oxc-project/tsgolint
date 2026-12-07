package no_unnecessary_boolean_literal_compare

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestNoUnnecessaryBooleanLiteralCompareRule(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.minimal.json", t, &NoUnnecessaryBooleanLiteralCompareRule, []rule_tester.ValidTestCase{
		{Code: `
      declare const varAny: any;
      varAny === true;
    `},
		{Code: `
      declare const varAny: any;
      varAny == false;
    `},
		{Code: `
      declare const varString: string;
      varString === false;
    `},
		{Code: `
      declare const varString: string;
      varString === true;
    `},
		{Code: `
      declare const varObject: {};
      varObject === true;
    `},
		{Code: `
      declare const varObject: {};
      varObject == false;
    `},
		{Code: `
      declare const varNullOrUndefined: null | undefined;
      varNullOrUndefined === false;
    `},
		{Code: `
      declare const varBooleanOrString: boolean | string;
      varBooleanOrString === false;
    `},
		{Code: `
      declare const varBooleanOrString: boolean | string;
      varBooleanOrString == true;
    `},
		{Code: `
      declare const varTrueOrStringOrUndefined: true | string | undefined;
      varTrueOrStringOrUndefined == true;
    `},
		{Code: `
      const test: <T>(someCondition: T) => void = someCondition => {
        if (someCondition === true) {
        }
      };
    `},
		{Code: `
      const test: <T>(someCondition: boolean | string) => void = someCondition => {
        if (someCondition === true) {
        }
      };
    `},
		{Code: `
      declare const varBooleanOrUndefined: boolean | undefined;
      varBooleanOrUndefined === true;
    `},
		{
			Code: `
        declare const varBooleanOrUndefined: boolean | undefined;
        varBooleanOrUndefined === true;
      `,
			Options: rule_tester.OptionsFromJSON[NoUnnecessaryBooleanLiteralCompareOptions](`{"allowComparingNullableBooleansToFalse": false}`),
		},
		{
			Code: `
        declare const varBooleanOrUndefined: boolean | undefined;
        varBooleanOrUndefined === false;
      `,
			Options: rule_tester.OptionsFromJSON[NoUnnecessaryBooleanLiteralCompareOptions](`{"allowComparingNullableBooleansToTrue": false}`),
		},
		{
			Code: `
        const test: <T extends boolean | undefined>(
          someCondition: T,
        ) => void = someCondition => {
          if (someCondition === true) {
          }
        };
      `,
			Options: rule_tester.OptionsFromJSON[NoUnnecessaryBooleanLiteralCompareOptions](`{"allowComparingNullableBooleansToFalse": false}`),
		},
		{
			Code: `
        const test: <T extends boolean | undefined>(
          someCondition: T,
        ) => void = someCondition => {
          if (someCondition === false) {
          }
        };
      `,
			Options: rule_tester.OptionsFromJSON[NoUnnecessaryBooleanLiteralCompareOptions](`{"allowComparingNullableBooleansToTrue": false}`),
		},
		{Code: "'false' === true;"},
		{Code: "'true' === false;"},
		{Code: `
const unconstrained: <T>(someCondition: T) => void = someCondition => {
  if (someCondition === true) {
  }
};
    `},
		{Code: `
const extendsUnknown: <T extends unknown>(
  someCondition: T,
) => void = someCondition => {
  if (someCondition === true) {
  }
};
    `},
		{
			Code: `
export function matches(x: 1 | true | undefined): boolean {
  return x === true;
}
      `,
			Options: rule_tester.OptionsFromJSON[NoUnnecessaryBooleanLiteralCompareOptions](`{"allowComparingNullableBooleansToTrue": false}`),
		},
		{
			Code: `
function f<T extends boolean | string>(x: T | undefined) {
  return x === true;
}
      `,
			Options: rule_tester.OptionsFromJSON[NoUnnecessaryBooleanLiteralCompareOptions](`{"allowComparingNullableBooleansToTrue": false}`),
		},
		{
			Code: `
function f<T extends boolean | string>(x: T | undefined) {
  return x === false;
}
      `,
			Options: rule_tester.OptionsFromJSON[NoUnnecessaryBooleanLiteralCompareOptions](`{"allowComparingNullableBooleansToFalse": false}`),
		},
		{
			Code: `
function f<T>(x: T | undefined) {
  return x === true;
}
      `,
			Options: rule_tester.OptionsFromJSON[NoUnnecessaryBooleanLiteralCompareOptions](`{"allowComparingNullableBooleansToTrue": false}`),
		},
		{
			Code: `
function f<T extends unknown>(x: T | undefined) {
  return x === true;
}
      `,
			Options: rule_tester.OptionsFromJSON[NoUnnecessaryBooleanLiteralCompareOptions](`{"allowComparingNullableBooleansToTrue": false}`),
		},
		{
			Code: `
function f<T extends never>(x: T | undefined) {
  return x === true;
}
      `,
			Options: rule_tester.OptionsFromJSON[NoUnnecessaryBooleanLiteralCompareOptions](`{"allowComparingNullableBooleansToTrue": false}`),
		},
		{
			Code: `
function f<T extends boolean>(x: T | undefined) {
  return x === true;
}
      `,
		},
		{
			Code: `
function f<T extends boolean>(x: T | undefined) {
  return x === false;
}
      `,
		},
		{
			Code: `
function f<T extends boolean>(x: T | undefined) {
  return x === true;
}
      `,
			Options: rule_tester.OptionsFromJSON[NoUnnecessaryBooleanLiteralCompareOptions](`{"allowComparingNullableBooleansToFalse": false}`),
		},
		{
			Code: `
function f<T extends boolean>(x: T | undefined) {
  return x === false;
}
      `,
			Options: rule_tester.OptionsFromJSON[NoUnnecessaryBooleanLiteralCompareOptions](`{"allowComparingNullableBooleansToTrue": false}`),
		},
		{
			Code: `
function f<T>(x: T | boolean) {
  return x === true;
}
      `,
		},
		{
			Code: `
function f<T extends any>(x: T | boolean) {
  return x === true;
}
      `,
		},
		{
			Code: `
function f<T extends unknown>(x: T | boolean) {
  return x === true;
}
      `,
		},
		{
			Code: `
function f<T extends never>(x: T) {
  return x === true;
}
      `,
		},
		{
			Code: `
declare const x: boolean | void;
x === true;
      `,
			Options: rule_tester.OptionsFromJSON[NoUnnecessaryBooleanLiteralCompareOptions](`{"allowComparingNullableBooleansToTrue": false}`),
		},
		{
			Code: `
interface Box<T> {
  v: T;
}
function f<T extends Box<T>>(x: T | boolean) {
  return x === true;
}
      `,
		},
		{
			Code: `
// @ts-expect-error circular constraint
function f<T extends U, U extends T>(x: T | undefined) {
  return x === true;
}
      `,
			Options: rule_tester.OptionsFromJSON[NoUnnecessaryBooleanLiteralCompareOptions](`{"allowComparingNullableBooleansToTrue": false}`),
		},
		{
			Code: `
// @ts-expect-error circular constraint
function f<T extends T | boolean>(x: T | undefined) {
  return x === true;
}
      `,
			Options: rule_tester.OptionsFromJSON[NoUnnecessaryBooleanLiteralCompareOptions](`{"allowComparingNullableBooleansToTrue": false}`),
		},
	}, []rule_tester.InvalidTestCase{
		{
			Code:   "true === true;",
			Output: []string{"true;"},
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "direct",
				},
			},
		},
		{
			Code:   "false !== true;",
			Output: []string{"!false;"},
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "negated",
				},
			},
		},
		{
			Code: `
        declare const varBoolean: boolean;
        if (varBoolean !== false) {
        }
      `,
			Output: []string{`
        declare const varBoolean: boolean;
        if (varBoolean) {
        }
      `,
			},
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "negated",
				},
			},
		},
		{
			Code: `
        declare const varTrue: true;
        if (varTrue !== true) {
        }
      `,
			Output: []string{`
        declare const varTrue: true;
        if (!varTrue) {
        }
      `,
			},
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "negated",
				},
			},
		},
		{
			Code: `
        declare const varTrueOrUndefined: true | undefined;
        if (varTrueOrUndefined === true) {
        }
      `,
			Output: []string{`
        declare const varTrueOrUndefined: true | undefined;
        if (varTrueOrUndefined) {
        }
      `,
			},
			Options: rule_tester.OptionsFromJSON[NoUnnecessaryBooleanLiteralCompareOptions](`{"allowComparingNullableBooleansToTrue": false}`),
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "comparingNullableToTrueDirect",
				},
			},
		},
		{
			Code: `
        declare const varFalseOrNull: false | null;
        if (varFalseOrNull !== true) {
        }
      `,
			Output: []string{`
        declare const varFalseOrNull: false | null;
        if (!varFalseOrNull) {
        }
      `,
			},
			Options: rule_tester.OptionsFromJSON[NoUnnecessaryBooleanLiteralCompareOptions](`{"allowComparingNullableBooleansToTrue": false}`),
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "comparingNullableToTrueNegated",
				},
			},
		},
		{
			Code: `
        declare const varBooleanOrNull: boolean | null;
        declare const otherBoolean: boolean;
        if (varBooleanOrNull === false && otherBoolean) {
        }
      `,
			Output: []string{`
        declare const varBooleanOrNull: boolean | null;
        declare const otherBoolean: boolean;
        if (!(varBooleanOrNull ?? true) && otherBoolean) {
        }
      `,
			},
			Options: rule_tester.OptionsFromJSON[NoUnnecessaryBooleanLiteralCompareOptions](`{"allowComparingNullableBooleansToFalse": false}`),
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "comparingNullableToFalse",
				},
			},
		},
		{
			Code: `
        declare const varBooleanOrNull: boolean | null;
        declare const otherBoolean: boolean;
        if (!(varBooleanOrNull === false) || otherBoolean) {
        }
      `,
			Output: []string{`
        declare const varBooleanOrNull: boolean | null;
        declare const otherBoolean: boolean;
        if ((varBooleanOrNull ?? true) || otherBoolean) {
        }
      `,
			},
			Options: rule_tester.OptionsFromJSON[NoUnnecessaryBooleanLiteralCompareOptions](`{"allowComparingNullableBooleansToFalse": false}`),
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "comparingNullableToFalse",
				},
			},
		},
		{
			Code: `
        declare const varTrueOrFalseOrUndefined: true | false | undefined;
        declare const otherBoolean: boolean;
        if (varTrueOrFalseOrUndefined !== false && !otherBoolean) {
        }
      `,
			Output: []string{`
        declare const varTrueOrFalseOrUndefined: true | false | undefined;
        declare const otherBoolean: boolean;
        if ((varTrueOrFalseOrUndefined ?? true) && !otherBoolean) {
        }
      `,
			},
			Options: rule_tester.OptionsFromJSON[NoUnnecessaryBooleanLiteralCompareOptions](`{"allowComparingNullableBooleansToFalse": false}`),
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "comparingNullableToFalse",
				},
			},
		},
		{
			Code: `
        declare const varBoolean: boolean;
        if (false !== varBoolean) {
        }
      `,
			Output: []string{`
        declare const varBoolean: boolean;
        if (varBoolean) {
        }
      `,
			},
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "negated",
				},
			},
		},
		{
			Code: `
        declare const varBoolean: boolean;
        if (true !== varBoolean) {
        }
      `,
			Output: []string{`
        declare const varBoolean: boolean;
        if (!varBoolean) {
        }
      `,
			},
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "negated",
				},
			},
		},
		{
			Code: `
        declare const x;
        if ((x instanceof Error) === false) {
        }
      `,
			Output: []string{`
        declare const x;
        if (!(x instanceof Error)) {
        }
      `,
			},
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "direct",
				},
			},
		},
		{
			Code: `
        declare const x;
        if (false === (x instanceof Error)) {
        }
      `,
			Output: []string{`
        declare const x;
        if (!(x instanceof Error)) {
        }
      `,
			},
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "direct",
				},
			},
		},
		{
			Code: `
        declare const x;
        if (x instanceof Error === false) {
        }
      `,
			Output: []string{`
        declare const x;
        if (!(x instanceof Error)) {
        }
      `,
			},
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "direct",
				},
			},
		},
		{
			Code: `
        declare const x;
        if (typeof x === 'string' === false) {
        }
      `,
			Output: []string{`
        declare const x;
        if (!(typeof x === 'string')) {
        }
      `,
			},
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "direct",
				},
			},
		},
		{
			Code: `
        declare const x;
        if (x instanceof Error === (false)) {
        }
      `,
			Output: []string{`
        declare const x;
        if (!(x instanceof Error)) {
        }
      `,
			},
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "direct",
				},
			},
		},
		{
			Code: `
        declare const x;
        if ((false) === x instanceof Error) {
        }
      `,
			Output: []string{`
        declare const x;
        if (!(x instanceof Error)) {
        }
      `,
			},
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "direct",
				},
			},
		},
		{
			Code: `
        declare const varBoolean: boolean;
        if (!(varBoolean !== false)) {
        }
      `,
			Output: []string{`
        declare const varBoolean: boolean;
        if (!varBoolean) {
        }
      `,
			},
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "negated",
				},
			},
		},
		{
			Code: `
        declare const varBoolean: boolean;
        if (!(varBoolean === false)) {
        }
      `,
			Output: []string{`
        declare const varBoolean: boolean;
        if (varBoolean) {
        }
      `,
			},
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "direct",
				},
			},
		},
		{
			Code: `
        declare const varBoolean: boolean;
        if (!(varBoolean instanceof Event == false)) {
        }
      `,
			Output: []string{`
        declare const varBoolean: boolean;
        if (varBoolean instanceof Event) {
        }
      `,
			},
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "direct",
				},
			},
		},
		{
			Code: `
        declare const varBoolean: boolean;
        if (varBoolean instanceof Event == false) {
        }
      `,
			Output: []string{`
        declare const varBoolean: boolean;
        if (!(varBoolean instanceof Event)) {
        }
      `,
			},
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "direct",
				},
			},
		},
		{
			Code: `
        declare const varBoolean: boolean;
        if (!((varBoolean ?? false) !== false)) {
        }
      `,
			Output: []string{`
        declare const varBoolean: boolean;
        if (!(varBoolean ?? false)) {
        }
      `,
			},
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "negated",
				},
			},
		},
		{
			Code: `
        declare const varBoolean: boolean;
        if (!((varBoolean ?? false) === false)) {
        }
      `,
			Output: []string{`
        declare const varBoolean: boolean;
        if ((varBoolean ?? false)) {
        }
      `,
			},
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "direct",
				},
			},
		},
		{
			Code: `
        declare const varBoolean: boolean;
        if (!((varBoolean ?? true) !== false)) {
        }
      `,
			Output: []string{`
        declare const varBoolean: boolean;
        if (!(varBoolean ?? true)) {
        }
      `,
			},
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "negated",
				},
			},
		},
		{
			Code: `
        const test: <T extends boolean>(someCondition: T) => void = someCondition => {
          if (someCondition === true) {
          }
        };
      `,
			Output: []string{`
        const test: <T extends boolean>(someCondition: T) => void = someCondition => {
          if (someCondition) {
          }
        };
      `,
			},
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "direct",
				},
			},
		},
		{
			Code: `
        const test: <T extends boolean>(someCondition: T) => void = someCondition => {
          if (!(someCondition !== false)) {
          }
        };
      `,
			Output: []string{`
        const test: <T extends boolean>(someCondition: T) => void = someCondition => {
          if (!someCondition) {
          }
        };
      `,
			},
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "negated",
				},
			},
		},
		{
			Code: `
        const test: <T extends boolean>(someCondition: T) => void = someCondition => {
          if (!((someCondition ?? true) !== false)) {
          }
        };
      `,
			Output: []string{`
        const test: <T extends boolean>(someCondition: T) => void = someCondition => {
          if (!(someCondition ?? true)) {
          }
        };
      `,
			},
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "negated",
				},
			},
		},
		{
			Code: `
function foo(): boolean {}
      `,
			TSConfig: "tsconfig.unstrict.json",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "noStrictNullCheck",
				},
			},
		},
		{
			Code: `
        function check(foo: boolean | null | undefined, func: (value?: true) => boolean): boolean {
          if (func() || foo === true) {}
          const conjunction = foo === true && func(foo);
          const negated = !(foo !== true);
          if ((foo === true) ?? func()) {}
          return foo === true;
        }
      `,
			Output: []string{`
        function check(foo: boolean | null | undefined, func: (value?: true) => boolean): boolean {
          if (func() || foo) {}
          const conjunction = (!!foo) && func(foo);
          const negated = (!!foo);
          if (((!!foo)) ?? func()) {}
          return (!!foo);
        }
      `},
			Options: rule_tester.OptionsFromJSON[NoUnnecessaryBooleanLiteralCompareOptions](`{"allowComparingNullableBooleansToTrue": false}`),
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "comparingNullableToTrueDirect"},
				{MessageId: "comparingNullableToTrueDirect"},
				{MessageId: "comparingNullableToTrueNegated"},
				{MessageId: "comparingNullableToTrueDirect"},
				{MessageId: "comparingNullableToTrueDirect"},
			},
		},
		// Leading comments and blank lines must not be duplicated (#1576)
		{
			Code: `
declare const a: boolean;
// @ts-expect-error intentional
a === true ? undeclaredVar : 0;

// hello
a === false;

function f(b: boolean) { return /* keep once */ b === true; }
      `,
			Output: []string{`
declare const a: boolean;
// @ts-expect-error intentional
a ? undeclaredVar : 0;

// hello
!a;

function f(b: boolean) { return /* keep once */ b; }
      `},
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "direct"},
				{MessageId: "direct"},
				{MessageId: "direct"},
			},
		},
		{
			Code: `
declare const a: boolean | undefined;
// @ts-expect-error intentional
const x: number = a === true;
      `,
			Output: []string{`
declare const a: boolean | undefined;
// @ts-expect-error intentional
const x: number = (!!a);
      `},
			Options: rule_tester.OptionsFromJSON[NoUnnecessaryBooleanLiteralCompareOptions](`{"allowComparingNullableBooleansToTrue": false}`),
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "comparingNullableToTrueDirect"},
			},
		},
		{
			Code: `
declare const a: boolean | undefined;
// hello
const x = a !== false;
// world
const y = a === false;
      `,
			Output: []string{`
declare const a: boolean | undefined;
// hello
const x = (a ?? true);
// world
const y = !(a ?? true);
      `},
			Options: rule_tester.OptionsFromJSON[NoUnnecessaryBooleanLiteralCompareOptions](`{"allowComparingNullableBooleansToFalse": false}`),
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "comparingNullableToFalse"},
				{MessageId: "comparingNullableToFalse"},
			},
		},
		// Preserve operator precedence when unwrapping negated comparisons (#1577)
		{
			Code: `
declare const a: number, b: number, c: boolean;
const r1 = c === !(a == b === false);
const r2 = typeof !(a < b === false);
const r3 = +!(a < b === false);
const r4 = void !(a < b === false);
const r5 = !(a == b === false) as unknown;
declare const o: unknown;
const r6 = typeof !(o instanceof Date === false);
async function f(x: number, y: number) { return await !(x < y === false); }
      `,
			Output: []string{`
declare const a: number, b: number, c: boolean;
const r1 = c === (a == b);
const r2 = typeof (a < b);
const r3 = +(a < b);
const r4 = void (a < b);
const r5 = (a == b) as unknown;
declare const o: unknown;
const r6 = typeof (o instanceof Date);
async function f(x: number, y: number) { return await (x < y); }
      `},
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "direct"},
				{MessageId: "direct"},
				{MessageId: "direct"},
				{MessageId: "direct"},
				{MessageId: "direct"},
				{MessageId: "direct"},
				{MessageId: "direct"},
			},
		},
		{
			Code: `
declare const a: number, b: number, c: boolean, obj: object, u: unknown;
const r1 = !(a == b === false) satisfies unknown;
const r2 = !!(a < b === false);
// @ts-expect-error testing exponentiation precedence
const r3 = 2 ** !(a < b === false);
const r4 = '' + !(a < b === false);
const r5 = <unknown>!(a < b === false);
const r6 = typeof !(u as boolean === false);
const r7 = !(a < b === false) && c;
const r8 = typeof !(c === false);
const r9 = typeof!(c === false);
const r10 = !(c === false)as unknown;
const r11 = !(c !== false)as unknown;
for (let x = !('a' in obj === false); ;) {}
      `,
			Output: []string{`
declare const a: number, b: number, c: boolean, obj: object, u: unknown;
const r1 = (a == b) satisfies unknown;
const r2 = !(a < b);
// @ts-expect-error testing exponentiation precedence
const r3 = 2 ** (a < b);
const r4 = '' + (a < b);
const r5 = <unknown>(a < b);
const r6 = typeof (u as boolean);
const r7 = a < b && c;
const r8 = typeof c;
const r9 = typeof c;
const r10 = c as unknown;
const r11 = !c as unknown;
for (let x = ('a' in obj); ;) {}
      `},
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "direct"},
				{MessageId: "direct"},
				{MessageId: "direct"},
				{MessageId: "direct"},
				{MessageId: "direct"},
				{MessageId: "direct"},
				{MessageId: "direct"},
				{MessageId: "direct"},
				{MessageId: "direct"},
				{MessageId: "direct"},
				{MessageId: "negated"},
				{MessageId: "direct"},
			},
		},
		// Avoid ASI breakage at statement boundaries (#1578)
		{
			Code: `
declare const a: boolean | undefined;
const x = 1
a === true
      `,
			Output: []string{`
declare const a: boolean | undefined;
const x = 1
!!a
      `},
			Options: rule_tester.OptionsFromJSON[NoUnnecessaryBooleanLiteralCompareOptions](`{"allowComparingNullableBooleansToTrue": false}`),
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "comparingNullableToTrueDirect"},
			},
		},
		{
			Code: `
declare const a: boolean | undefined;
const x = 1
!(a !== true)
      `,
			Output: []string{`
declare const a: boolean | undefined;
const x = 1
!!a
      `},
			Options: rule_tester.OptionsFromJSON[NoUnnecessaryBooleanLiteralCompareOptions](`{"allowComparingNullableBooleansToTrue": false}`),
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "comparingNullableToTrueNegated"},
			},
		},
		{
			Code: `
declare const a: boolean | undefined;
const x = 1
a !== false
      `,
			Output: []string{`
declare const a: boolean | undefined;
const x = 1
a ?? true
      `},
			Options: rule_tester.OptionsFromJSON[NoUnnecessaryBooleanLiteralCompareOptions](`{"allowComparingNullableBooleansToFalse": false}`),
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "comparingNullableToFalse"},
			},
		},
		{
			Code: `
declare const a: boolean | undefined;
declare function bar(): void;
const x = 1
a === true && bar()
      `,
			Output: []string{`
declare const a: boolean | undefined;
declare function bar(): void;
const x = 1
;(!!a) && bar()
      `},
			Options: rule_tester.OptionsFromJSON[NoUnnecessaryBooleanLiteralCompareOptions](`{"allowComparingNullableBooleansToTrue": false}`),
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "comparingNullableToTrueDirect"},
			},
		},
		{
			Code: `
declare const a: boolean | undefined;
declare function bar(): void;
const x = 1
a !== false && bar()
      `,
			Output: []string{`
declare const a: boolean | undefined;
declare function bar(): void;
const x = 1
;(a ?? true) && bar()
      `},
			Options: rule_tester.OptionsFromJSON[NoUnnecessaryBooleanLiteralCompareOptions](`{"allowComparingNullableBooleansToFalse": false}`),
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "comparingNullableToFalse"},
			},
		},
		{
			Code: `
declare const a: boolean | undefined;
declare function bar(): void;
const x = 1;
a !== false && bar()
      `,
			Output: []string{`
declare const a: boolean | undefined;
declare function bar(): void;
const x = 1;
(a ?? true) && bar()
      `},
			Options: rule_tester.OptionsFromJSON[NoUnnecessaryBooleanLiteralCompareOptions](`{"allowComparingNullableBooleansToFalse": false}`),
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "comparingNullableToFalse"},
			},
		},
		{
			Code: `
declare const cond: boolean, a: boolean | undefined;
declare function bar(): void;
const x = 1
if (cond)
  a !== false && bar()
      `,
			Output: []string{`
declare const cond: boolean, a: boolean | undefined;
declare function bar(): void;
const x = 1
if (cond)
  (a ?? true) && bar()
      `},
			Options: rule_tester.OptionsFromJSON[NoUnnecessaryBooleanLiteralCompareOptions](`{"allowComparingNullableBooleansToFalse": false}`),
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "comparingNullableToFalse"},
			},
		},
		{
			Code: `
declare const a: number, b: number, flag: boolean;
const x = 1
!(a == b === false) as unknown
const y = 2
true === (flag)
const z = 3
true === +a < 0
      `,
			Output: []string{`
declare const a: number, b: number, flag: boolean;
const x = 1
;(a == b) as unknown
const y = 2
;(flag)
const z = 3
;+a < 0
      `},
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "direct"},
				{MessageId: "direct"},
				{MessageId: "direct"},
			},
		},
		// Nullable unions containing boolean-constrained type parameters (#1579)
		{
			Code: `
function f1<T extends boolean>(x: T | undefined) {
  return x === true;
}
function f2<T extends boolean>(x: T | null) {
  if (x !== true) {}
}
function f3<T extends boolean | undefined>(x: T | null) {
  return x === true;
}
function f4<T extends boolean, U extends T>(x: U | undefined) {
  if (x === true) {}
}
      `,
			Output: []string{`
function f1<T extends boolean>(x: T | undefined) {
  return (!!x);
}
function f2<T extends boolean>(x: T | null) {
  if (!x) {}
}
function f3<T extends boolean | undefined>(x: T | null) {
  return (!!x);
}
function f4<T extends boolean, U extends T>(x: U | undefined) {
  if (x) {}
}
      `},
			Options: rule_tester.OptionsFromJSON[NoUnnecessaryBooleanLiteralCompareOptions](`{"allowComparingNullableBooleansToTrue": false}`),
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "comparingNullableToTrueDirect"},
				{MessageId: "comparingNullableToTrueNegated"},
				{MessageId: "comparingNullableToTrueDirect"},
				{MessageId: "comparingNullableToTrueDirect"},
			},
		},
		{
			Code: `
function f1<T extends boolean>(x: T | undefined) {
  return x === false;
}
function f2<T extends boolean>(x: T | null) {
  return x !== false;
}
      `,
			Output: []string{`
function f1<T extends boolean>(x: T | undefined) {
  return !(x ?? true);
}
function f2<T extends boolean>(x: T | null) {
  return (x ?? true);
}
      `},
			Options: rule_tester.OptionsFromJSON[NoUnnecessaryBooleanLiteralCompareOptions](`{"allowComparingNullableBooleansToFalse": false}`),
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "comparingNullableToFalse"},
				{MessageId: "comparingNullableToFalse"},
			},
		},
		{
			Code: `
function f<T extends boolean, U extends boolean>(x: T | U) {
  return x === true;
}
      `,
			Output: []string{`
function f<T extends boolean, U extends boolean>(x: T | U) {
  return x;
}
      `},
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "direct"},
			},
		},
		{
			Code: `
function f<T extends never>(x: T | boolean) {
  return x === true;
}
      `,
			Output: []string{`
function f<T extends never>(x: T | boolean) {
  return x;
}
      `},
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "direct"},
			},
		},
		{
			Code: `
function f1<T extends boolean>(x: T | null | undefined) {
  return x === true;
}
function f2<T extends true>(x: T | undefined) {
  return x === true;
}
function f3<T extends boolean, U extends T | null>(x: U | undefined) {
  return x === true;
}
function f4<T extends undefined>(x: T | boolean) {
  return x === true;
}
      `,
			Output: []string{`
function f1<T extends boolean>(x: T | null | undefined) {
  return (!!x);
}
function f2<T extends true>(x: T | undefined) {
  return (!!x);
}
function f3<T extends boolean, U extends T | null>(x: U | undefined) {
  return (!!x);
}
function f4<T extends undefined>(x: T | boolean) {
  return (!!x);
}
      `},
			Options: rule_tester.OptionsFromJSON[NoUnnecessaryBooleanLiteralCompareOptions](`{"allowComparingNullableBooleansToTrue": false}`),
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "comparingNullableToTrueDirect"},
				{MessageId: "comparingNullableToTrueDirect"},
				{MessageId: "comparingNullableToTrueDirect"},
				{MessageId: "comparingNullableToTrueDirect"},
			},
		},
		{
			Code: `
function f<T extends boolean>(x: T | undefined) {
  return x === true;
}
      `,
			Output: []string{`
function f<T extends boolean>(x: T | undefined) {
  return x;
}
      `},
			TSConfig: "tsconfig.unstrict.json",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "noStrictNullCheck"},
				{MessageId: "direct"},
			},
		},
		{
			Code: `
declare const a: number, b: number, c: boolean, cond: boolean, maybeBool: boolean | undefined;
declare const obj: { a?: boolean };
declare const p: Promise<boolean>;
declare function sideEffect(): void;
let assigned: boolean;
assigned = !(a < b === false);
const r1 = maybeBool ?? !(a < b === false);
const r2 = !(a < b === false) || c;
const r3 = !(a < b === false) ? 1 : 2;
const r4 = cond ? !(a < b === false) : false;
const r5 = (sideEffect(), !(a < b === false));
const r6 = (!(c === false))?.toString();
const r7 = new Boolean(!(a < b === false));
// @ts-expect-error testing delete operand precedence
const r8 = delete !(a < b === false);
const r9 = typeof !(!c === false);
const r10 = typeof !(delete obj.a === false);
// @ts-expect-error testing exponentiation precedence
const r11 = (!(c === false)) ** 2;
function* gen(x: number, y: number) { yield !(x < y === false); }
async function af() { return typeof !(await p === false); }
      `,
			Output: []string{`
declare const a: number, b: number, c: boolean, cond: boolean, maybeBool: boolean | undefined;
declare const obj: { a?: boolean };
declare const p: Promise<boolean>;
declare function sideEffect(): void;
let assigned: boolean;
assigned = a < b;
const r1 = maybeBool ?? a < b;
const r2 = a < b || c;
const r3 = a < b ? 1 : 2;
const r4 = cond ? a < b : false;
const r5 = (sideEffect(), a < b);
const r6 = (c)?.toString();
const r7 = new Boolean(a < b);
// @ts-expect-error testing delete operand precedence
const r8 = delete (a < b);
const r9 = typeof !c;
const r10 = typeof delete obj.a;
// @ts-expect-error testing exponentiation precedence
const r11 = (c) ** 2;
function* gen(x: number, y: number) { yield x < y; }
async function af() { return typeof await p; }
      `},
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "direct"},
				{MessageId: "direct"},
				{MessageId: "direct"},
				{MessageId: "direct"},
				{MessageId: "direct"},
				{MessageId: "direct"},
				{MessageId: "direct"},
				{MessageId: "direct"},
				{MessageId: "direct"},
				{MessageId: "direct"},
				{MessageId: "direct"},
				{MessageId: "direct"},
				{MessageId: "direct"},
				{MessageId: "direct"},
			},
		},
		{
			Code: `
declare const c: boolean, obj: object;
declare function fn(x: boolean): boolean;
for (const k = !('a' in obj === false); ;) {}
for (!('a' in obj === false); ;) {}
for (let x = !('a' in obj === c === false); ;) {}
for (let x = !(c === 'a' in obj === false); ;) {}
for (let x = !('a' in obj as boolean === false); ;) {}
for (let x = !('a' in obj satisfies boolean === false); ;) {}
for (let f = () => !('a' in obj === false); ;) {}
for (let x = [!('a' in obj === false)]; ;) {}
for (let x = c ? false : !('a' in obj === false); ;) {}
for (let x = !(('a' in obj) === false); ;) {}
for (let x = !(c === false); ;) {}
for (; !('a' in obj === false); ) {}
for (let x = fn(!('a' in obj === false)); ;) {}
for (let x = { k: !('a' in obj === false) }; ;) {}
for (let x = c ? !('a' in obj === false) : false; ;) {}
for (let f = () => { return !('a' in obj === false); }; ;) {}
for (let s = ` + "`" + `${!('a' in obj === false)}` + "`" + `; ;) {}
      `,
			Output: []string{`
declare const c: boolean, obj: object;
declare function fn(x: boolean): boolean;
for (const k = ('a' in obj); ;) {}
for (('a' in obj); ;) {}
for (let x = ('a' in obj === c); ;) {}
for (let x = (c === 'a' in obj); ;) {}
for (let x = ('a' in obj as boolean); ;) {}
for (let x = ('a' in obj satisfies boolean); ;) {}
for (let f = () => ('a' in obj); ;) {}
for (let x = [('a' in obj)]; ;) {}
for (let x = c ? false : ('a' in obj); ;) {}
for (let x = ('a' in obj); ;) {}
for (let x = c; ;) {}
for (; 'a' in obj; ) {}
for (let x = fn('a' in obj); ;) {}
for (let x = { k: 'a' in obj }; ;) {}
for (let x = c ? 'a' in obj : false; ;) {}
for (let f = () => { return 'a' in obj; }; ;) {}
for (let s = ` + "`" + `${'a' in obj}` + "`" + `; ;) {}
      `},
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "direct"},
				{MessageId: "direct"},
				{MessageId: "direct"},
				{MessageId: "direct"},
				{MessageId: "direct"},
				{MessageId: "direct"},
				{MessageId: "direct"},
				{MessageId: "direct"},
				{MessageId: "direct"},
				{MessageId: "direct"},
				{MessageId: "direct"},
				{MessageId: "direct"},
				{MessageId: "direct"},
				{MessageId: "direct"},
				{MessageId: "direct"},
				{MessageId: "direct"},
				{MessageId: "direct"},
			},
		},
		{
			Code: `
declare const c: boolean, s: string, obj: object;
declare let n: number;
declare const \u0061: boolean;
declare function keep(x: boolean): void;
function f1() { return!(c === false); }
function f2() {
  return
  c === false;
}
function* g() { yield!(c === false); }
const r1 = void!(c === false);
// @ts-expect-error testing in token separation
const r2 = !(c === false)in obj;
// @ts-expect-error testing instanceof token separation
const r3 = !(c === false)instanceof Object;
const r4 = typeof!(\u0061 === false);
// @ts-expect-error testing slash token separation
const r5 = 1/!(/a/.test(s) === false);
keep(c<!(!--n === false));
      `,
			Output: []string{`
declare const c: boolean, s: string, obj: object;
declare let n: number;
declare const \u0061: boolean;
declare function keep(x: boolean): void;
function f1() { return c; }
function f2() {
  return
  !c;
}
function* g() { yield c; }
const r1 = void c;
// @ts-expect-error testing in token separation
const r2 = c in obj;
// @ts-expect-error testing instanceof token separation
const r3 = c instanceof Object;
const r4 = typeof \u0061;
// @ts-expect-error testing slash token separation
const r5 = 1/ /a/.test(s);
keep(c< !--n);
      `},
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "direct"},
				{MessageId: "direct"},
				{MessageId: "direct"},
				{MessageId: "direct"},
				{MessageId: "direct"},
				{MessageId: "direct"},
				{MessageId: "direct"},
				{MessageId: "direct"},
				{MessageId: "direct"},
			},
		},
		{
			Code: "declare const a: boolean;\na === true",
			Output: []string{
				"declare const a: boolean;\na",
			},
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "direct"},
			},
		},
		{
			Code: `
declare function dec(target: unknown, ctx: unknown): void;
const objBool = !({ a: true }.a === false);
!({ a: true }.a === false);
const fn1 = () => !({ a: true }.a === false);
const fn2 = () => !({ a: true }.a === false) && true;
true === function () { return true; }();
!(async function f() {}.length === 0 === false);
true === class { static a = true; }.a;
true === @dec class { static a = true; }.a;
const x = 1
!({ a: true }.a === false)
      `,
			Output: []string{`
declare function dec(target: unknown, ctx: unknown): void;
const objBool = { a: true }.a;
({ a: true }.a);
const fn1 = () => ({ a: true }.a);
const fn2 = () => ({ a: true }.a) && true;
(function () { return true; }());
(async function f() {}.length === 0);
(class { static a = true; }.a);
(@dec class { static a = true; }.a);
const x = 1
;({ a: true }.a)
      `},
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "direct"},
				{MessageId: "direct"},
				{MessageId: "direct"},
				{MessageId: "direct"},
				{MessageId: "direct"},
				{MessageId: "direct"},
				{MessageId: "direct"},
				{MessageId: "direct"},
				{MessageId: "direct"},
			},
		},
		{
			Code: `
declare const async: boolean;
true === async
function afterAsync() {}
      `,
			Output: []string{`
declare const async: boolean;
async
function afterAsync() {}
      `},
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "direct"},
			},
		},
		{
			Code: `
// @ts-expect-error sloppy-mode identifier
declare const let: boolean[];
// @ts-expect-error sloppy-mode identifier
true === let[0];
      `,
			Output: []string{`
// @ts-expect-error sloppy-mode identifier
declare const let: boolean[];
// @ts-expect-error sloppy-mode identifier
(let[0]);
      `},
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "direct"},
			},
		},
		{
			Code: `
// @ts-expect-error sloppy-mode identifier
declare const let: (boolean | undefined)[];
// @ts-expect-error sloppy-mode identifier
false !== let[0];
      `,
			Output: []string{`
// @ts-expect-error sloppy-mode identifier
declare const let: (boolean | undefined)[];
// @ts-expect-error sloppy-mode identifier
(let[0] ?? true);
      `},
			Options: rule_tester.OptionsFromJSON[NoUnnecessaryBooleanLiteralCompareOptions](`{"allowComparingNullableBooleansToFalse": false}`),
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "comparingNullableToFalse"},
			},
		},
		{
			Code: `
declare const cond: boolean, a: boolean | undefined;
if (cond) {} else!(a === false)
const x = 1
false !== { a }.a
      `,
			Output: []string{`
declare const cond: boolean, a: boolean | undefined;
if (cond) {} else a ?? true
const x = 1
;({ a }.a ?? true)
      `},
			Options: rule_tester.OptionsFromJSON[NoUnnecessaryBooleanLiteralCompareOptions](`{"allowComparingNullableBooleansToFalse": false}`),
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "comparingNullableToFalse"},
				{MessageId: "comparingNullableToFalse"},
			},
		},
		{
			Code: `
declare const n: number, s: string, u: unknown, flag: boolean;
function firstInBlock() {
  true === (flag)
}
const x1 = 1
true === [0].includes(n)
const x2 = 2
true === -n < 0
const x3 = 3
true === /a/.test(s)
const x4 = 4
true === ` + "`a`" + `.includes('a')
const x5 = 5
true === <boolean>u
      `,
			Output: []string{`
declare const n: number, s: string, u: unknown, flag: boolean;
function firstInBlock() {
  (flag)
}
const x1 = 1
;[0].includes(n)
const x2 = 2
;-n < 0
const x3 = 3
;/a/.test(s)
const x4 = 4
;` + "`a`" + `.includes('a')
const x5 = 5
;<boolean>u
      `},
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "direct"},
				{MessageId: "direct"},
				{MessageId: "direct"},
				{MessageId: "direct"},
				{MessageId: "direct"},
				{MessageId: "direct"},
			},
		},
		{
			Code: `
declare const cond: boolean, a: boolean | undefined, u: unknown;
declare function bar(): void;
const x = 1;
(a === true)
if (cond)
  a === true && bar()
label: a === true && bar()
const r = u as boolean | undefined === true;
      `,
			Output: []string{`
declare const cond: boolean, a: boolean | undefined, u: unknown;
declare function bar(): void;
const x = 1;
((!!a))
if (cond)
  (!!a) && bar()
label: (!!a) && bar()
const r = (!!(u as boolean | undefined));
      `},
			Options: rule_tester.OptionsFromJSON[NoUnnecessaryBooleanLiteralCompareOptions](`{"allowComparingNullableBooleansToTrue": false}`),
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "comparingNullableToTrueDirect"},
				{MessageId: "comparingNullableToTrueDirect"},
				{MessageId: "comparingNullableToTrueDirect"},
				{MessageId: "comparingNullableToTrueDirect"},
			},
		},
		{
			Code: `
declare const cond: boolean, a: boolean | undefined;
declare function bar(): void;
while (cond)
  a !== false && bar()
label: a !== false && bar()
const x = 1
/* comment */
a !== false && bar()
      `,
			Output: []string{`
declare const cond: boolean, a: boolean | undefined;
declare function bar(): void;
while (cond)
  (a ?? true) && bar()
label: (a ?? true) && bar()
const x = 1
/* comment */
;(a ?? true) && bar()
      `},
			Options: rule_tester.OptionsFromJSON[NoUnnecessaryBooleanLiteralCompareOptions](`{"allowComparingNullableBooleansToFalse": false}`),
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "comparingNullableToFalse"},
				{MessageId: "comparingNullableToFalse"},
				{MessageId: "comparingNullableToFalse"},
			},
		},
		{
			Code: `
declare const a: boolean;
const x1 =
  a // trailing comment
  === true;
const x2 = a /* c */ === true;
const x3 = (
  // c
  a
) === true;
// keep once
!(a === false);
      `,
			Output: []string{`
declare const a: boolean;
const x1 =
  a;
const x2 = a;
const x3 = (
  // c
  a
);
// keep once
a;
      `},
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "direct"},
				{MessageId: "direct"},
				{MessageId: "direct"},
				{MessageId: "direct"},
			},
		},
	})
}
