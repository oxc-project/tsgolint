package no_deprecated

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestNoDeprecatedRule(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.includeTypes.json", t, &NoDeprecatedRule, []rule_tester.ValidTestCase{
		{Code: `/** @deprecated */ var a;`},
		{Code: `/** @deprecated */ var a = 1;`},
		{Code: `/** @deprecated */ let a;`},
		{Code: `/** @deprecated */ let a = 1;`},
		{Code: `/** @deprecated */ const a = 1;`},
		{Code: `/** @deprecated */ declare var a: number;`},
		{Code: `/** @deprecated */ declare let a: number;`},
		{Code: `/** @deprecated */ declare const a: number;`},
		{Code: `/** @deprecated */ export var a = 1;`},
		{Code: `/** @deprecated */ export let a = 1;`},
		{Code: `/** @deprecated */ export const a = 1;`},
		{Code: `const [/** @deprecated */ a] = [b];`},
		{Code: `const [/** @deprecated */ a] = b;`},
		{Code: `
      const a = {
        b: 1,
        /** @deprecated */ c: 2,
      };

      a.b;
    `},
		{Code: `
      const a = {
        b: 1,
        /** @deprecated */ c: 2,
      };

      a?.b;
    `},
		{Code: `
      declare const a: {
        b: 1;
        /** @deprecated */ c: 2;
      };

      a.b;
    `},
		{Code: `
      class A {
        b: 1;
        /** @deprecated */ c: 2;
      }

      new A().b;
    `},
		{Code: `
      class A {
        accessor b: 1;
        /** @deprecated */ accessor c: 2;
      }

      new A().b;
    `},
		{Code: `
      declare class A {
        /** @deprecated */
        static b: string;
        static c: string;
      }

      A.c;
    `},
		{Code: `
      declare class A {
        /** @deprecated */
        static accessor b: string;
        static accessor c: string;
      }

      A.c;
    `},
		{Code: `
      namespace A {
        /** @deprecated */
        export const b = '';
        export const c = '';
      }

      A.c;
    `},
		{Code: `
      enum A {
        /** @deprecated */
        b = 'b',
        c = 'c',
      }

      A.c;
    `},
		{Code: `
      function a(value: 'b' | undefined): void;
      /** @deprecated */
      function a(value: 'c' | undefined): void;
      function a(value: string | undefined): void {
        // ...
      }

      a('b');
    `},
		{Code: `
      function a(value: 'b' | undefined): void;
      /** @deprecated */
      function a(value: 'c' | undefined): void;
      function a(value: string | undefined): void {
        // ...
      }

      export default a('b');
    `},
		{Code: `
      function notDeprecated(): object {
        return {};
      }

      export default notDeprecated();
    `},
		{Code: `
      import { deprecatedFunctionWithOverloads } from './deprecated';

      const foo = deprecatedFunctionWithOverloads();
    `},
		{Code: `
      import * as imported from './deprecated';

      const foo = imported.deprecatedFunctionWithOverloads();
    `},
		{Code: `
      import { ClassWithDeprecatedConstructor } from './deprecated';

      const foo = new ClassWithDeprecatedConstructor();
    `},
		{Code: `
      import * as imported from './deprecated';

      const foo = new imported.ClassWithDeprecatedConstructor();
    `},
		{Code: `
      class A {
        a(value: 'b'): void;
        /** @deprecated */
        a(value: 'c'): void;
      }
      declare const foo: A;
      foo.a('b');
    `},
		{Code: `
      const A = class {
        /** @deprecated */
        constructor();
        constructor(arg: string);
        constructor(arg?: string) {}
      };

      new A('a');
    `},
		{Code: `
      type A = {
        (value: 'b'): void;
        /** @deprecated */
        (value: 'c'): void;
      };
      declare const foo: A;
      foo('b');
    `},
		{Code: `
      declare const a: {
        new (value: 'b'): void;
        /** @deprecated */
        new (value: 'c'): void;
      };
      new a('b');
    `},
		{Code: `
      namespace assert {
        export function fail(message?: string | Error): never;
        /** @deprecated since v10.0.0 - use fail([message]) or other assert functions instead. */
        export function fail(actual: unknown, expected: unknown): never;
      }

      assert.fail('');
    `},
		{Code: `
      import assert from 'node:assert';

      assert.fail('');
    `},
		{Code: `
      declare module 'deprecations' {
        /** @deprecated */
        export const value = true;
      }

      import { value } from 'deprecations';
    `},
		{Code: `
      /** @deprecated Use ts directly. */
      export * as ts from 'typescript';
    `},
		{Code: `
      export {
        /** @deprecated Use ts directly. */
        default as ts,
      } from 'typescript';
    `},
		{Code: `
      export { deprecatedFunction as 'bur' } from './deprecated';
    `},
		{Code: `
      export { 'deprecatedFunction' } from './deprecated';
    `},
		{Code: `
      namespace A {
        /** @deprecated */
        export type B = string;
        export type C = string;
        export type D = string;
      }

      export type D = A.C | A.D;
    `},
		{Code: `
      interface Props {
        anchor: 'foo';
      }
      declare const x: Props;
      const { anchor = '' } = x;
    `},
		{Code: `
      namespace Foo {}

      /**
       * @deprecated
       */
      export import Bar = Foo;
    `},
		{Code: `
      /**
       * @deprecated
       */
      export import Bar = require('./deprecated');
    `},
		{Code: `
      interface Props {
        anchor: 'foo';
      }
      declare const x: { bar: Props };
      const {
        bar: { anchor = '' },
      } = x;
    `},
		{Code: `
      interface Props {
        anchor: 'foo';
      }
      declare const x: [item: Props];
      const [{ anchor = 'bar' }] = x;
    `},
		{Code: `function fn(/** @deprecated */ foo = 4) {}`},
		{Code: `
        async function fn() {
          const d = await import('./deprecated.js');
          d.default;
        }
      `, TSConfig: "./tsconfig.moduleResolution-node16.json"},
		{Code: `call();`},
		{Code: `
      class Foo implements Foo {
        get bar(): number {
          return 42;
        }

        baz(): number {
          return this.bar;
        }
      }
    `},
		{Code: `
      declare namespace JSX {}

      <foo bar={1} />;
    `},
		{Code: `
      declare namespace JSX {
        interface IntrinsicElements {
          foo: any;
        }
      }

      <foo bar={1} />;
    `},
		{Code: `
      declare namespace JSX {
        interface IntrinsicElements {
          foo: unknown;
        }
      }

      <foo bar={1} />;
    `},
		{Code: `
      declare namespace JSX {
        interface IntrinsicElements {
          foo: {
            bar: any;
          };
        }
      }
      <foo bar={1} />;
    `},
		{Code: `
      declare namespace JSX {
        interface IntrinsicElements {
          foo: {
            bar: unknown;
          };
        }
      }
      <foo bar={1} />;
    `},
		{Code: `
      export {
        /** @deprecated */
        foo,
      };
    `},
		{
			Tsx: true,
			Code: `
/** @deprecated */
function A() {
  return <div />;
}

const a = <A></A>;
      `, Options: rule_tester.OptionsFromJSON[NoDeprecatedOptions](`{"allow": [{"from": "file", "name": "A"}]}`)},
		{Code: `
/** @deprecated */
declare class A {}

new A();
      `, Options: rule_tester.OptionsFromJSON[NoDeprecatedOptions](`{"allow": [{"from": "file", "name": "A"}]}`)},
		{Code: `
/** @deprecated */
const deprecatedValue = 45;
const bar = deprecatedValue;
      `, Options: rule_tester.OptionsFromJSON[NoDeprecatedOptions](`{"allow": [{"from": "file", "name": "deprecatedValue"}]}`)},
		{Code: `
class MyClass {
  /** @deprecated */
  #privateProp = 42;
  value = this.#privateProp;
}
      `, Options: rule_tester.OptionsFromJSON[NoDeprecatedOptions](`{"allow": [{"from": "file", "name": "privateProp"}]}`)},
		{Code: `
/** @deprecated */
const deprecatedValue = 45;
const bar = deprecatedValue;
      `, Options: rule_tester.OptionsFromJSON[NoDeprecatedOptions](`{"allow": [{"from": "file", "name": "deprecatedValue"}]}`)},
		{Code: `
import { exists } from 'fs';
exists('/foo');
      `, Options: rule_tester.OptionsFromJSON[NoDeprecatedOptions](`{"allow": [{"from": "package", "name": "exists", "package": "fs"}]}`)},
		{Code: `
const { exists } = import('fs');
exists('/foo');
      `, Options: rule_tester.OptionsFromJSON[NoDeprecatedOptions](`{"allow": [{"from": "package", "name": "exists", "package": "fs"}]}`)},
		{Code: `
      declare const test: string;
      const bar = { test };
    `},
		{Code: `
      const a = {
        /** @deprecated */
        b: 'string',
      };

      const complex = Symbol() as any;
      const c = a[complex];
    `},
		{Code: `
      const a = {
        b: 'string',
      };

      const c = a['b'];
    `},
		{Code: `
        interface AllowedType {
          /** @deprecated */
          prop: string;
        }

        const obj: AllowedType = {
          prop: 'test',
        };

        const value = obj['prop'];
      `, Options: rule_tester.OptionsFromJSON[NoDeprecatedOptions](`{"allow": [{"from": "file", "name": "AllowedType"}]}`)},
		{Code: `
      const a = {
        /** @deprecated */
        b: 'string',
      };

      const key = {};
      const c = a[key as any];
    `},
		{Code: `
      const a = {
        /** @deprecated */
        b: 'string',
      };

      const key = Symbol();
      const c = a[key as any];
    `},
		{Code: `
      const a = {
        /** @deprecated */
        b: 'string',
      };

      const key = undefined;
      const c = a[key as any];
    `},
		{Code: `
      const a = {
        /** @deprecated */
        b: 'string',
      };

      const c = a['nonExistentProperty'];
    `},
		{Code: `
      const a = {
        /** @deprecated */
        b: 'string',
      };

      function getKey() {
        return 'c';
      }

      const c = a[getKey()];
    `},
		{Code: `
      const a = {
        /** @deprecated */
        b: 'string',
      };

      const key = {};
      const c = a[key];
    `},
		{Code: `
      const stringObj = new String('b');
      const a = {
        /** @deprecated */
        b: 'string',
      };
      const c = a[stringObj];
    `},
		{Code: `
      const a = {
        /** @deprecated */
        b: 'string',
      };

      const key = Symbol('key');
      const c = a[key];
    `},
		{Code: `
      const a = {
        /** @deprecated */
        b: 'string',
      };

		const key = null;
		const c = a[key as any];
	`},
		{Code: `
		interface MyInterface {
			/** @deprecated */
			prop: string;
		}
		declare const obj: MyInterface;
		const key = 'prop';
		const { [key]: value } = obj;
	`},
		{Code: `
		interface MyInterface {
			/** @deprecated */
			prop: string;
		}
		declare const obj: MyInterface;
		declare const key: string;
		const { [key]: value } = obj;
	`},
		{Code: `
		declare const key: string;
		const obj = {
			[key]: 'value',
		};
	`},
		{Code: `
		export class Test {
	/** @deprecated Use something else instead */
	public get foo(): number {
		return 42;
	}
}
		`},
		{Code: `const DISALLOWED_CATEGORY_ITEM_REGEXP: RegExp = /regexp/;
			const content = "";
			const result = [...content.matchAll(DISALLOWED_CATEGORY_ITEM_REGEXP)].map(([, term, description, name, link]) => ({ link, }));`,
		},
		{Code: `
export interface ErrorOptions {
  /** @deprecated Use status instead. */
  statusCode?: number;

  status?: number;
}

const x: ErrorOptions = null!

x.statusCode;
      `, Options: rule_tester.OptionsFromJSON[NoDeprecatedOptions](`{"allow": ["statusCode"]}`)},
		{Code: `
        interface ErrorOptions {
          /** @deprecated Use status instead. */
          statusCode?: number;

          status?: number;
        }

        declare function showError(error: ErrorOptions): void;
        declare const statusCodeName: 'statusCode';

        showError({
          ['statusCode']: 500,
        });

        showError({
          [statusCodeName]: 500,
        });
      `, Options: rule_tester.OptionsFromJSON[NoDeprecatedOptions](`{"allow": [{"from": "file", "name": "statusCode"}]}`)},
		{Code: `
        declare module 'error-options' {
          export interface ErrorOptions {
            /** @deprecated Use status instead. */
            statusCode?: number;

            status?: number;
          }

          export function showError(error: ErrorOptions): void;
        }

        import { showError } from 'error-options';

        declare const statusCodeName: 'statusCode';

        showError({
          ['statusCode']: 500,
        });

        showError({
          [statusCodeName]: 500,
        });
      `, Options: rule_tester.OptionsFromJSON[NoDeprecatedOptions](`{"allow": [{"from": "package", "name": "statusCode", "package": "error-options"}]}`)},
		{Code: `
        declare module 'error-options' {
          export interface ErrorOptions {
            /** @deprecated Use status instead. */
            statusCode?: number;

            status?: number;
          }

          export function showError(error: ErrorOptions): void;
        }

        import { showError } from 'error-options';

        declare const statusCodeName: 'statusCode';

        showError({
          ['statusCode']: 500,
        });

        showError({
          [statusCodeName]: 500,
        });
      `, Options: rule_tester.OptionsFromJSON[NoDeprecatedOptions](`{"allow": ["statusCode"]}`)},
		{Code: `
			interface NavItemOptions { text: string; icon?: string }
			interface AutoLinkOptions extends NavItemOptions { link: string }
			interface SidebarGroupOptions extends NavItemOptions {
				prefix?: string;
				link?: string;
				children: SidebarItemOptions[];
			}
			interface SidebarStructureOptions extends NavItemOptions {
				prefix?: string;
				link?: string;
				children: "structure";
			}
			type SidebarItemOptions = AutoLinkOptions | SidebarGroupOptions | SidebarStructureOptions | string;
			type SidebarArrayOptions = SidebarItemOptions[];
			type SidebarObjectOptions = Record<string, SidebarArrayOptions | "structure" | false>;
			type SidebarOptions = SidebarArrayOptions | SidebarObjectOptions | "structure" | false;
			declare const sidebar: (options: SidebarOptions) => SidebarOptions;

			sidebar({
				"/": [{
					text: "Demo",
					prefix: "demo/",
					link: "demo/",
					children: "structure",
				}],
			});
		`},
		{
			Code: `import { normalVariable } from './release-port-normal';
void { normalVariable };`,
			Files: map[string]string{
				"release-port-normal.ts": "export const normalVariable = 1;",
			},
		},
		// A circular alias chain must not make the alias walk loop forever.
		// The cases that import './file' set FileName, so that './file' is the file under test.
		{Code: `export { x } from './file';`, FileName: "file.ts"},
		{
			Code:     `export { default } from './circular-reexport';`,
			FileName: "file.ts",
			Files: map[string]string{
				"circular-reexport.ts": "export { default } from './file';",
			},
		},
		{
			Code: `import value from './circular-import-a';
void value;`,
			Files: map[string]string{
				"circular-import-a.ts": "import value from './circular-import-b';\nexport default value;",
				"circular-import-b.ts": "import value from './circular-import-a';\nexport default value;",
			},
		},
		{
			Code: `
/** @deprecated Use a literal key. */
const key = 'x';
const obj = { x: 1 };
obj[key];
obj[(key)];
      `,
		},
		// Concise arrow function parameters remain declarations (#1582)
		{
			Code: `
const f = (/** @deprecated */ dep: number) => 1;
      `,
		},
		{
			Code: `
/** @deprecated */
const dep = 1;
const f = (dep: number) => dep;
      `,
		},
		{
			Code: `
/** @deprecated */
const dep = 1;
const f = (dep) => dep;
      `,
		},
		{
			Code: `
/** @deprecated */
const dep = 1;
const f = ({ dep }: { dep: number }) => dep;
      `,
		},
		{
			Code: `
/** @deprecated */
class Dep {}
const f = () => class {};
const g = () => class Dep {};
      `,
		},
		// Destructuring defaults and rest bindings are not property reads (#1583)
		{
			Code: `
declare const obj2: {
  ok?: number;
  /** @deprecated */
  def?: number;
};
const def = 1;
const { ok = def } = obj2;
      `,
		},
		{
			Code: `
declare const arr: number[] & {
  /** @deprecated */
  d?: number;
  /** @deprecated */
  rest?: number;
};
const d = 1;
const [x = d, ...rest] = arr;
      `,
		},
		{
			Code: `
declare const obj: {
  ok: number;
  /** @deprecated */
  rest: number;
};
const { ok, ...rest } = obj;
      `,
		},
		{
			Code: `
declare const obj: { a: number };
/** @deprecated */
const { a: local } = obj;
      `,
		},
		{
			Code: `
declare const arr: number[];
/** @deprecated */
const [x] = arr;
      `,
		},
		{
			Code: `
declare const obj: { ok: number; extra: number };
/** @deprecated */
const { ok, ...rest } = obj;
      `,
		},
		{
			Code: `
declare const obj: { a: number };
/** @deprecated */
const { a } = obj;
      `,
		},
		{
			Code: `
declare const obj: {
  a?: number;
  /** @deprecated */
  local?: number;
  /** @deprecated */
  fallback?: number;
};
const key = 'a';
const fallback = 1;
const { [key]: local = fallback } = obj;
      `,
		},
		{
			Code: `
declare const obj: {
  'a'?: number;
  /** @deprecated */
  local?: number;
  /** @deprecated */
  fallback?: number;
};
const fallback = 1;
const { 'a': local = fallback } = obj;
      `,
		},
		{
			Code: `
interface Obj {
  ok?: number;
  /** @deprecated */
  def?: number;
}
const def = 1;
function f({ ok = def }: Obj) {
  return ok;
}
      `,
		},
		{
			Code: `
const fallback = 'x';
try {} catch ({ message: msg = fallback }: any) {
  void msg;
}
      `,
		},
		// Private identifier in-check with allow (#1584)
		{
			Code: `
class C {
  /** @deprecated */
  #secret = 1;
  m() {
    return #secret in this;
  }
}
      `,
			Options: rule_tester.OptionsFromJSON[NoDeprecatedOptions](`{"allow": [{"from": "file", "name": "secret"}]}`),
		},
		// Element access calling non-deprecated overloads and respecting allow (#1585)
		{
			Code: `
declare const obj: {
  /** @deprecated */
  fn(x: string): void;
  fn(x: number): void;
};
const key = 'fn';
obj['fn'](1);
(obj['fn'])(1);
obj[key](1);
      `,
		},
		{
			Code: `
interface Obj {
  /** @deprecated */
  fn?(x: string): void;
  fn?(x: number): void;
}
declare const obj: Obj | undefined;
obj?.['fn']?.(1);
      `,
		},
		{
			Code: `
class C {
  /** @deprecated */
  constructor(x: string);
  constructor(x: number);
  constructor(x: string | number) {}
}
const obj = { C };
new obj['C'](1);
new (obj['C'])(1);
      `,
		},
		{
			Code: `
declare const obj: {
  /** @deprecated */
  tag(strings: TemplateStringsArray, x: string): void;
  tag(strings: TemplateStringsArray, x: number): void;
};
obj['tag']` + "`${1}`" + `;
      `,
		},
		{
			Code: `
interface A {
  /** @deprecated */
  fn(x: string): void;
  fn(x: number): void;
}
interface B {
  fn(x: number): void;
}
declare const obj: A | B;
obj['fn'](1);
      `,
		},
		{
			Code: `
declare const obj: {
  cb: {
    /** @deprecated */
    (x: string): void;
    (x: number): void;
  };
};
obj['cb'](1);
      `,
		},
		{
			Code: `
interface Fn {
  /** @deprecated */
  (x: string): void;
  (x: number): void;
}
declare const dict: Record<string, Fn>;
dict['k'](1);
      `,
		},
		{
			Code: `
interface Fn {
  /** @deprecated */
  (x: string): void;
  (x: number): void;
}
declare const dict: Record<string, Fn>;
dict['k']('x');
      `,
			Options: rule_tester.OptionsFromJSON[NoDeprecatedOptions](`{"allow": ["k"]}`),
		},
		{
			Code: `
interface Fn {
  /** @deprecated */
  (x: string): void;
  (x: number): void;
}
declare const dict: Record<string, Fn>;
dict['k']('x');
      `,
			Options: rule_tester.OptionsFromJSON[NoDeprecatedOptions](`{"allow": [{"from": "file", "name": "Fn"}]}`),
		},
		{
			Code: `
interface Obj {
  /** @deprecated */
  fn(x: string): void;
  fn(x: number): void;
}
declare const obj: undefined | Obj;
obj?.['fn']('x');
      `,
			Options: rule_tester.OptionsFromJSON[NoDeprecatedOptions](`{"allow": [{"from": "file", "name": "Obj"}]}`),
		},
		{
			Code: `
interface Obj {
  /** @deprecated */
  fn(x: string): void;
  fn(x: number): void;
}
declare const obj: undefined | Obj;
obj?.['fn']('x');
      `,
			Options: rule_tester.OptionsFromJSON[NoDeprecatedOptions](`{"allow": [{"from": "file", "name": "fn"}]}`),
		},
		{
			Code: `
import * as imported from './deprecated';
imported['deprecatedFunctionWithOverloads']();
      `,
		},
		{
			Code: `
interface Foo {
  /** @deprecated */
  bar: number;
}
declare const f: Foo;
const key = 'bar';
f['bar'];
f[key];
      `,
			Options: rule_tester.OptionsFromJSON[NoDeprecatedOptions](`{"allow": [{"from": "file", "name": "bar"}]}`),
		},
		{
			Code: `
interface Foo {
  /** @deprecated */
  bar: number;
}
declare const f: Foo;
f['bar'];
      `,
			Options: rule_tester.OptionsFromJSON[NoDeprecatedOptions](`{"allow": ["bar"]}`),
		},
		{
			Code: `
interface BarType {
  value: number;
}
interface Foo {
  /** @deprecated */
  bar: BarType;
}
declare const f: Foo;
f['bar'];
      `,
			Options: rule_tester.OptionsFromJSON[NoDeprecatedOptions](`{"allow": [{"from": "file", "name": "BarType"}]}`),
		},
		{
			Code: `
declare const obj: {
  /** @deprecated */
  fn(x: string): void;
  fn(x: number): void;
};
obj['fn']('x');
      `,
			Options: rule_tester.OptionsFromJSON[NoDeprecatedOptions](`{"allow": [{"from": "file", "name": "fn"}]}`),
		},
		{
			Code: `
declare module 'my-pkg' {
  export interface Foo {
    /** @deprecated */
    bar: number;
  }
}
import type { Foo } from 'my-pkg';
declare const f: Foo;
f['bar'];
      `,
			Options: rule_tester.OptionsFromJSON[NoDeprecatedOptions](`{"allow": [{"from": "package", "package": "my-pkg", "name": "bar"}]}`),
		},
		{
			Code: `
'abc'['substr'](0, 1);
      `,
			Options: rule_tester.OptionsFromJSON[NoDeprecatedOptions](`{"allow": [{"from": "lib", "name": "substr"}]}`),
		},
		{
			Code: `
import type { Foo } from './element-access-allow';
declare const f: Foo;
f['bar'];
      `,
			Files: map[string]string{
				"element-access-allow.ts": "export interface Foo {\n  /** @deprecated */\n  bar: number;\n}\n",
			},
			Options: rule_tester.OptionsFromJSON[NoDeprecatedOptions](`{"allow": [{"from": "file", "path": "./element-access-allow.ts", "name": "bar"}]}`),
		},
		{
			Code: `
import * as barrel from './element-access-barrel';
barrel['fn']();
barrel['val'];
      `,
			Files: map[string]string{
				"element-access-origin.ts": "/** @deprecated */\nexport function fn() {}\n/** @deprecated */\nexport const val = 1;\n",
				"element-access-barrel.ts": "export { fn, val } from './element-access-origin';\n",
			},
			Options: rule_tester.OptionsFromJSON[NoDeprecatedOptions](`{"allow": [{"from": "file", "path": "./element-access-origin.ts", "name": ["fn", "val"]}]}`),
		},
		{
			Code: `
declare function definePlain<T extends Record<string, unknown>>(fields: T): T;
declare function defineUnion<T extends Record<string, unknown>>(
  fields: T | { fields: T },
): T;
declare function defineReadonly<T extends Record<string, unknown>>(
  fields: Readonly<T>,
): T;

export const plain = definePlain({
  /** @deprecated Use ` + "`current`" + ` instead. */
  old: 1,
  current: 2,
});

export const union = defineUnion({
  /** @deprecated Use ` + "`current`" + ` instead. */
  old: 1,
  current: 2,
});

export const ro = defineReadonly({
  /** @deprecated Use ` + "`current`" + ` instead. */
  old: 1,
  current: 2,
});
      `,
		},
		{
			Code: `
declare function definePlain<T extends Record<string, unknown>>(fields: T): T;

export const members = definePlain({
  /** @deprecated */
  oldMethod() {},
  /** @deprecated */
  get oldAcc() {
    return 1;
  },
  set oldAcc(_v: number) {},
  /** @deprecated */
  ['oldComputed']: 1,
});

interface PlainBase {
  old?: number;
}
declare function extendPlain<T extends Record<string, unknown>>(
  fields: PlainBase & T,
): PlainBase & T;

export const extended = extendPlain({
  /** @deprecated Local note. */
  old: 1,
});

const old = 1;
export const shorthandGeneric = definePlain({
  /** @deprecated Local note. */
  old,
});
export const shorthandPlain = {
  /** @deprecated Local note. */
  old,
};
      `,
		},
		{
			Code: `
interface Legacy {
  /** @deprecated Use ` + "`status`" + ` instead. */
  code: number;
  name: string;
}

declare const legacy: Legacy;
declare function each<T>(cases: readonly T[]): T;
declare function testEach<T extends any[] | [any]>(cases: readonly T[]): T;
declare function eachReadonly<T>(cases: readonly Readonly<T>[]): T;

export const inferredFirst = each([legacy, { code: 500 }]);
export const inferredSecond = each([{ code: 500 }, legacy]);
export const inferredMultipleFirst = each([legacy, { code: 400 }, { code: 500 }]);
export const inferredMultipleSecond = each([{ code: 400 }, { code: 500 }, legacy]);
export const rowsFirst = testEach([
  ['legacy', legacy],
  ['plain object', { code: 500 }],
]);
export const rowsSecond = testEach([
  ['plain object', { code: 500 }],
  ['legacy', legacy],
]);
export const rowsMultipleFirst = testEach([
  ['legacy', legacy],
  ['plain 400', { code: 400 }],
  ['plain 500', { code: 500 }],
]);
export const rowsMultipleSecond = testEach([
  ['plain 400', { code: 400 }],
  ['plain 500', { code: 500 }],
  ['legacy', legacy],
]);
export const readonlyFirst = eachReadonly([legacy, { code: 500 }]);
export const readonlySecond = eachReadonly([{ code: 500 }, legacy]);
export const readonlyMultipleFirst = eachReadonly([legacy, { code: 400 }, { code: 500 }]);
export const readonlyMultipleSecond = eachReadonly([{ code: 400 }, { code: 500 }, legacy]);

declare function runEach<T>(cases: readonly (() => T)[]): T;
export const callbackMultiple = runEach([
  () => legacy,
  () => ({ code: 400 }),
  () => ({ code: 500 }),
]);
export const spreadMultiple = each([legacy, ...[{ code: 400 }], { code: 500 }]);

const plainSibling = { code: 400 };
export const externalPlainSibling = each([legacy, plainSibling, { code: 500 }]);

declare function eachLegacy<T>(cases: readonly (Legacy | T)[]): T;
export const explicitUnionNonLegacy = eachLegacy([{ code: 400 }, { code: 500 }]);

const code = 500;
export const shorthandSibling = each([legacy, { code }]);
export const accessorSibling = each([
  legacy,
  {
    get code() {
      return 500;
    },
    set code(_v: number) {},
  },
]);
export const computedSibling = each([legacy, { ['code']: 500 }]);
export const nestedSibling = each([{ item: legacy }, { item: { code: 500 } }]);
export const selfDeprecatedSibling = each([
  legacy,
  {
    /** @deprecated Local note. */
    code: 500,
  },
]);
      `,
		},
	}, []rule_tester.InvalidTestCase{
		{
			Tsx: true,
			Code: `
        interface AProps {
          /** @deprecated */
          b: number | string;
        }

        function A(props: AProps) {
          return <div />;
        }

        const a = <A b="" />;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        /** @deprecated */ var a = undefined;
        a;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        /** @deprecated */ export var a = undefined;
        a;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        /** @deprecated */ let a = undefined;
        a;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        /** @deprecated */ export let a = undefined;
        a;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        /** @deprecated */ let aLongName = undefined;
        aLongName;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        /** @deprecated */ const a = { b: 1 };
        const c = a;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        /** @deprecated Reason. */ const a = { b: 1 };
        const c = a;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecatedWithReason",
				},
			},
		},
		{
			Code: `
        /** @deprecated */ const a = { b: 1 };
        const { c = a } = {};
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        /** @deprecated */ const a = { b: 1 };
        const [c = a] = [];
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        /** @deprecated */ const a = { b: 1 };
        console.log(a);
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: "\n        /** @deprecated */ const a = 'foo';\n        import(`./path/${a}.js`);\n      ",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        declare function log(...args: unknown): void;

        /** @deprecated */ const a = { b: 1 };

        log(a);
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        /** @deprecated */ const a = { b: 1 };
        console.log(a.b);
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        /** @deprecated */ const a = { b: 1 };
        console.log(a?.b);
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        /** @deprecated */ const a = { b: { c: 1 } };
        a.b.c;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        /** @deprecated */ const a = { b: { c: 1 } };
        a.b?.c;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        /** @deprecated */ const a = { b: { c: 1 } };
        a?.b?.c;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        const a = {
          /** @deprecated */ b: { c: 1 },
        };
        a.b.c;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        declare const a: {
          /** @deprecated */ b: { c: 1 };
        };
        a.b.c;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        /** @deprecated */ const a = { b: 1 };
        const c = a.b;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        /** @deprecated */ const a = { b: 1 };
        const { c } = a.b;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        /** @deprecated */
        declare const test: string;
        const myObj = {
          prop: test,
          deep: {
            prop: test,
          },
        };
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        /** @deprecated */
        declare const test: string;
        const bar = {
          test,
        };
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        /** @deprecated */ const a = { b: 1 };
        const { c = 'd' } = a.b;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        /** @deprecated */ const a = { b: 1 };
        const { c: d } = a.b;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        /** @deprecated */
        declare const a: string[];
        const [b] = [a];
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        /** @deprecated */
        class A {}

        new A();
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        /** @deprecated */
        export class A {}

        new A();
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        /** @deprecated */
        const A = class {};

        new A();
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        /** @deprecated */
        declare class A {}

        new A();
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        const A = class {
          /** @deprecated */
          constructor() {}
        };

        new A();
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        const A = class {
          /** @deprecated */
          constructor();
          constructor(arg: string);
          constructor(arg?: string) {}
        };

        new A();
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        declare const A: {
          /** @deprecated */
          new (): string;
        };

        new A();
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        /** @deprecated */
        declare class A {
          constructor();
        }

        new A();
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        class A {
          /** @deprecated */
          b: string;
        }

        declare const a: A;

        const { b } = a;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        declare class A {
          /** @deprecated */
          b(): string;
        }

        declare const a: A;

        a.b;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        declare class A {
          /** @deprecated */
          b(): string;
        }

        declare const a: A;

        a.b();
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        declare class A {
          /** @deprecated */
          b: () => string;
        }

        declare const a: A;

        a.b;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        declare class A {
          /** @deprecated */
          b: () => string;
        }

        declare const a: A;

        a.b();
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        interface A {
          /** @deprecated */
          b: () => string;
        }

        declare const a: A;

        a.b();
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        class A {
          /** @deprecated */
          b(): string {
            return '';
          }
        }

        declare const a: A;

        a.b();
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        declare class A {
          /** @deprecated Use b(value). */
          b(): string;
          b(value: string): string;
        }

        declare const a: A;

        a.b();
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecatedWithReason",
				},
			},
		},
		{
			Code: `
        declare class A {
          /** @deprecated */
          static b: string;
        }

        A.b;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        declare const a: {
          /** @deprecated */
          b: string;
        };

        a.b;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        interface A {
          /** @deprecated */
          b: string;
        }

        declare const a: A;

        a.b;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        export interface A {
          /** @deprecated */
          b: string;
        }

        declare const a: A;

        a.b;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        interface A {
          /** @deprecated */
          b: string;
        }

        declare const a: A;

        const { b } = a;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        type A = {
          /** @deprecated */
          b: string;
        };

        declare const a: A;

        const { b } = a;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        export type A = {
          /** @deprecated */
          b: string;
        };

        declare const a: A;

        const { b } = a;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        type A = () => {
          /** @deprecated */
          b: string;
        };

        declare const a: A;

        const { b } = a();
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        /** @deprecated */
        type A = string[];

        declare const a: A;

        const [b] = a;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        namespace A {
          /** @deprecated */
          export const b = '';
        }

        A.b;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        export namespace A {
          /** @deprecated */
          export const b = '';
        }

        A.b;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        namespace A {
          /** @deprecated */
          export function b() {}
        }

        A.b();
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        namespace assert {
          export function fail(message?: string | Error): never;
          /** @deprecated since v10.0.0 - use fail([message]) or other assert functions instead. */
          export function fail(actual: unknown, expected: unknown): never;
        }

        assert.fail({}, {});
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecatedWithReason",
				},
			},
		},
		{
			Code: `
        import assert from 'node:assert';

        assert.fail({}, {});
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecatedWithReason",
				},
			},
		},
		{
			Code: `
        /** @deprecated */
        enum A {
          a,
        }

        A.a;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        enum A {
          /** @deprecated */
          a,
        }

        A.a;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        /** @deprecated */
        function a() {}

        a();
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        /** @deprecated */
        function a(): void;
        function a() {}

        a();
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        function a(): void;
        /** @deprecated */
        function a(value: string): void;
        function a(value?: string) {}

        a('');
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        type A = {
          (value: 'b'): void;
          /** @deprecated */
          (value: 'c'): void;
        };
        declare const foo: A;
        foo('c');
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        function a(
          /** @deprecated */
          b?: boolean,
        ) {
          return b;
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        export function isTypeFlagSet(
          type: ts.Type,
          flagsToCheck: ts.TypeFlags,
          /** @deprecated This param is not used and will be removed in the future. */
          isReceiver?: boolean,
        ): boolean {
          const flags = getTypeFlags(type);

          if (isReceiver && flags & ANY_OR_UNKNOWN) {
            return true;
          }

          return (flags & flagsToCheck) !== 0;
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecatedWithReason",
				},
			},
		},
		{
			Code: "\n        /** @deprecated */\n        declare function a(...args: unknown[]): string;\n\n        a``;\n      ",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Tsx: true,
			Code: `
        /** @deprecated */
        const A = () => <div />;

        const a = <A />;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Tsx: true,
			Code: `
        /** @deprecated */
        const A = () => <div />;

        const a = <A></A>;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Tsx: true,
			Code: `
        /** @deprecated */
        function A() {
          return <div />;
        }

        const a = <A />;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Tsx: true,
			Code: `
        /** @deprecated */
        function A() {
          return <div />;
        }

        const a = <A></A>;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        /** @deprecated */
        export type A = string;
        export type B = string;
        export type C = string;

        export type D = A | B | C;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        namespace A {
          /** @deprecated */
          export type B = string;
          export type C = string;
          export type D = string;
        }

        export type D = A.B | A.C | A.D;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        interface Props {
          /** @deprecated */
          anchor: 'foo';
        }
        declare const x: Props;
        const { anchor = '' } = x;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        interface Props {
          /** @deprecated */
          anchor: 'foo';
        }
        declare const x: { bar: Props };
        const {
          bar: { anchor = '' },
        } = x;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        interface Props {
          /** @deprecated */
          anchor: 'foo';
        }
        declare const x: [item: Props];
        const [{ anchor = 'bar' }] = x;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        interface Props {
          /** @deprecated */
          foo: Props;
        }
        declare const x: Props;
        const { foo = x } = x;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        import { DeprecatedClass } from './deprecated';

        const foo = new DeprecatedClass();
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        import { DeprecatedClass } from './deprecated';

        declare function inject(something: new () => unknown): void;

        inject(DeprecatedClass);
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        import { deprecatedVariable } from './deprecated';

        const foo = deprecatedVariable;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        import { DeprecatedClass } from './deprecated';

        declare const x: DeprecatedClass;

        const { foo } = x;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        import { deprecatedFunction } from './deprecated';

        deprecatedFunction();
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        import * as imported from './deprecated';

        const foo = new imported.NormalClass();
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        import { NormalClass } from './deprecated';

        const foo = new NormalClass();
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        import * as imported from './deprecated';

        const foo = imported.NormalClass;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        import { NormalClass } from './deprecated';

        const foo = NormalClass;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        import { normalVariable } from './deprecated';

        const foo = normalVariable;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        import * as imported from './deprecated';

        const foo = imported.normalVariable;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        import * as imported from './deprecated';

        const { normalVariable } = imported;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        import { deprecatedVariable } from './deprecated';

        const test = {
          someField: deprecatedVariable,
        };
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        import { normalFunction } from './deprecated';

        const foo = normalFunction;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        import * as imported from './deprecated';

        const foo = imported.normalFunction;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        import * as imported from './deprecated';

        const { normalFunction } = imported;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        import { normalFunction } from './deprecated';

        const foo = normalFunction();
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        import * as imported from './deprecated';

        const foo = imported.normalFunction();
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        import { deprecatedFunctionWithOverloads } from './deprecated';

        const foo = deprecatedFunctionWithOverloads('a');
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        import * as imported from './deprecated';

        const foo = imported.deprecatedFunctionWithOverloads('a');
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Skip: true, // Behavior doesn't make sense - detecting alias deprecation reasons is not implemented
			Code: `
        import { reexportedDeprecatedFunctionWithOverloads } from './deprecated';

        const foo = reexportedDeprecatedFunctionWithOverloads;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecatedWithReason",
				},
			},
		},
		{
			Skip: true,
			Code: `
        import * as imported from './deprecated';

        const foo = imported.reexportedDeprecatedFunctionWithOverloads;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecatedWithReason",
				},
			},
		},
		{
			Skip: true, // Behavior doesn't make sense - detecting alias deprecation reasons is not implemented
			Code: `
        import * as imported from './deprecated';

        const { reexportedDeprecatedFunctionWithOverloads } = imported;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecatedWithReason",
				},
			},
		},
		{
			Skip: true, // Behavior doesn't make sense - detecting alias deprecation reasons is not implemented
			Code: `
        import { reexportedDeprecatedFunctionWithOverloads } from './deprecated';

        const foo = reexportedDeprecatedFunctionWithOverloads();
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecatedWithReason",
				},
			},
		},
		{
			Skip: true, // Behavior doesn't make sense - detecting alias deprecation reasons is not implemented
			Code: `
        import * as imported from './deprecated';

        const foo = imported.reexportedDeprecatedFunctionWithOverloads();
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecatedWithReason",
				},
			},
		},
		{
			Skip: true, // Behavior doesn't make sense - detecting alias deprecation reasons is not implemented
			Code: `
        import { reexportedDeprecatedFunctionWithOverloads } from './deprecated';

        const foo = reexportedDeprecatedFunctionWithOverloads('a');
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecatedWithReason",
				},
			},
		},
		{
			Skip: true, // Behavior doesn't make sense - detecting alias deprecation reasons is not implemented
			Code: `
        import * as imported from './deprecated';

        const foo = imported.reexportedDeprecatedFunctionWithOverloads('a');
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecatedWithReason",
				},
			},
		},
		{
			Code: `
        import { ClassWithDeprecatedConstructor } from './deprecated';

        const foo = new ClassWithDeprecatedConstructor('a');
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        import * as imported from './deprecated';

        const foo = new imported.ClassWithDeprecatedConstructor('a');
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        import { ReexportedClassWithDeprecatedConstructor } from './deprecated';

        const foo = ReexportedClassWithDeprecatedConstructor;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecatedWithReason",
				},
			},
		},
		{
			Code: `
        import * as imported from './deprecated';

        const foo = imported.ReexportedClassWithDeprecatedConstructor;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecatedWithReason",
				},
			},
		},
		{
			Code: `
        import * as imported from './deprecated';

        const { ReexportedClassWithDeprecatedConstructor } = imported;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecatedWithReason",
				},
			},
		},
		{
			Code: `
        import { ReexportedClassWithDeprecatedConstructor } from './deprecated';

        const foo = ReexportedClassWithDeprecatedConstructor();
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecatedWithReason",
				},
			},
		},
		{
			Code: `
        import * as imported from './deprecated';

        const foo = imported.ReexportedClassWithDeprecatedConstructor();
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecatedWithReason",
				},
			},
		},
		{
			Code: `
        import { ReexportedClassWithDeprecatedConstructor } from './deprecated';

        const foo = ReexportedClassWithDeprecatedConstructor('a');
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecatedWithReason",
				},
			},
		},
		{
			Code: `
        import * as imported from './deprecated';

        const foo = imported.ReexportedClassWithDeprecatedConstructor('a');
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecatedWithReason",
				},
			},
		},
		{
			Skip: true, // Default import deprecation not fully supported
			Code: `
        import imported from './deprecated';

        imported;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        async function fn() {
          const d = await import('./deprecated.js');
          d.default.default;
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        /** @deprecated */
        interface Foo {}

        class Bar implements Foo {}
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        /** @deprecated */
        interface Foo {}

        export class Bar implements Foo {}
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        /** @deprecated */
        interface Foo {}

        interface Baz {}

        export class Bar implements Baz, Foo {}
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        /** @deprecated */
        class Foo {}

        export class Bar extends Foo {}
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        /** @deprecated */
        declare function decorator(constructor: Function);

        @decorator
        export class Foo {}
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        /** @deprecated */
        function a(): object {
          return {};
        }

        export default a();
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
class A {
  /** @deprecated */
  constructor() {}
}

class B extends A {
  constructor() {
    /** should report but does not */
    super();
  }
}
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
class A {
  /** @deprecated test reason*/
  constructor() {}
}

class B extends A {
  constructor() {
    /** should report but does not */
    super();
  }
}
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecatedWithReason",
				},
			},
		},
		{
			Skip: true, // Requires React type definitions to detect deprecated HTML/ARIA attributes like aria-grabbed
			Tsx:  true,
			Code: `const a = <div aria-grabbed></div>;`,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecatedWithReason",
				},
			},
		},
		{
			Skip: true, // JSX attribute deprecation not fully implemented
			Code: `
        declare namespace JSX {
          interface IntrinsicElements {
            'foo-bar:baz-bam': {
              name: string;
              /**
               * @deprecated
               */
              deprecatedProp: string;
            };
          }
        }

        const componentDashed = <foo-bar:baz-bam name="e" deprecatedProp="oh no" />;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Skip: true, // JSX attribute deprecation not fully implemented
			Tsx:  true,
			Code: `
        import * as React from 'react';

        interface Props {
          /**
           * @deprecated
           */
          deprecatedProp: string;
        }

        interface Tab {
          List: React.FC<Props>;
        }

        const Tab: Tab = {
          List: () => <div>Hi</div>,
        };

        const anotherExample = <Tab.List deprecatedProp="oh no" />;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
import { exists } from 'fs';
exists('/foo');
      `,
			Options: rule_tester.OptionsFromJSON[NoDeprecatedOptions](`{"allow": [{"from": "package", "name": "exists", "package": "hoge"}]}`),
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecatedWithReason",
				},
			},
		},
		{
			Code: `
        declare class A {
          /** @deprecated */
          accessor b: () => string;
        }

        declare const a: A;

        a.b;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        declare class A {
          /** @deprecated */
          accessor b: () => string;
        }

        declare const a: A;

        a.b();
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        class A {
          /** @deprecated */
          accessor b = (): string => {
            return '';
          };
        }

        declare const a: A;

        a.b();
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        declare class A {
          /** @deprecated */
          static accessor b: () => string;
        }

        A.b();
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        class A {
          /** @deprecated */
          #b = () => {};

          c() {
            this.#b();
          }
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        const a = {
          /** @deprecated */
          b: 'string',
        };

        const c = a['b'];
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        const a = {
          /** @deprecated */
          b: 'string',
        };
        const x = 'b';
        const c = a[x];
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        const a = {
          /** @deprecated */
          [2]: 'string',
        };
        const x = 'b';
        const c = a[2];
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        const a = {
          /** @deprecated reason for deprecation */
          b: 'string',
        };

        const key = 'b';
        const stringKey = key as const;
        const c = a[stringKey];
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecatedWithReason",
				},
			},
		},
		{
			Code: `
        enum Keys {
          B = 'b',
        }

        const a = {
          /** @deprecated reason for deprecation */
          b: 'string',
        };

        const key = Keys.B;
        const c = a[key];
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecatedWithReason",
				},
			},
		},
		{
			Code: "\n        const a = {\n          /** @deprecated */\n          b: 'string',\n        };\n\n        const key = `b`;\n        const c = a[key];\n      ",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        const stringObj = 'b';
        const a = {
          /** @deprecated */
          b: 'string',
        };
        const c = a[stringObj];
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        import { deprecatedFunction } from './deprecated';

        export { deprecatedFunction };
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        export { deprecatedFunction } from './deprecated';
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        export type { T, U } from './deprecated';
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecatedWithReason",
				},
			},
		},
		{
			Skip: true, // Default import re-export deprecation not fully supported
			Code: `
        export { default as foo } from './deprecated';
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        export { deprecatedFunction as bar } from './deprecated';
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		// Case 1: inherited method call (no override in Child)
		{
			Code: `
        class Base {
          /** @deprecated */
          searchPaths(): string[] { return []; }
        }
        class Child extends Base {}
        const child = new Child();
        child.searchPaths();
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `
        class Base {
          /** @deprecated use newMethod() instead */
          searchPaths(): string[] { return []; }
        }
        class Child extends Base {}
        const child = new Child();
        child.searchPaths();
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecatedWithReason",
				},
			},
		},
		{
			Code: `
        interface ErrorOptions {
          /** @deprecated Use code instead. */
          "": number;

          /** @deprecated Use status instead. */
          statusCode?: number;

          status?: number;
        }

        interface MethodOptions {
          /** @deprecated Use status instead. */
          statusCode(): number;
        }

        declare function showError(error: ErrorOptions): void;
        declare function showMethodError(error: MethodOptions): void;
        declare const emptyName: '';
        declare const statusCode: number;
        declare const statusCodeName: 'statusCode';

        showError({
          "": 500,
        });

        showError({
          [""]: 500,
        });

        showError({
          [emptyName]: 500,
        });

        showError({
          statusCode: 500,
        });

        showError({
          statusCode,
        });

        showError({
          ['statusCode']: 500,
        });

        showError({
          [statusCodeName]: 500,
        });

        showError({
          get statusCode() {
            return 500;
          },
        });

        showError({
          set statusCode(value: number) {},
        });

        showMethodError({
          statusCode() {
            return 500;
          },
        });
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecatedWithReason",
					Line:      24,
					Column:    11,
					EndColumn: 13,
				},
				{
					MessageId: "deprecatedWithReason",
					Line:      28,
					Column:    11,
					EndColumn: 15,
				},
				{
					MessageId: "deprecatedWithReason",
					Line:      32,
					Column:    11,
					EndColumn: 22,
				},
				{
					MessageId: "deprecatedWithReason",
					Line:      36,
					Column:    11,
					EndColumn: 21,
				},
				{
					MessageId: "deprecatedWithReason",
					Line:      40,
					Column:    11,
					EndColumn: 21,
				},
				{
					MessageId: "deprecatedWithReason",
					Line:      44,
					Column:    11,
					EndColumn: 25,
				},
				{
					MessageId: "deprecatedWithReason",
					Line:      48,
					Column:    11,
					EndColumn: 27,
				},
				{
					MessageId: "deprecatedWithReason",
					Line:      52,
					Column:    15,
					EndColumn: 25,
				},
				{
					MessageId: "deprecatedWithReason",
					Line:      58,
					Column:    15,
					EndColumn: 25,
				},
				{
					MessageId: "deprecatedWithReason",
					Line:      62,
					Column:    11,
					EndColumn: 21,
				},
			},
		},
		{
			Code: `
        interface ErrorOptions {
          /** @deprecated Use status instead. */
          statusCode?: number;

          status?: number;
        }

        declare function showError(error: ErrorOptions): void;

        showError({
          statusCode: 500,
        });
      `,
			Options: rule_tester.OptionsFromJSON[NoDeprecatedOptions](`{"allow": [{"from": "file", "name": "statusCode", "path": "other-file.ts"}]}`),
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecatedWithReason",
					Line:      12,
					Column:    11,
					EndColumn: 21,
				},
			},
		},
		{
			Code: `interface Something {
  /**
   * @deprecated
   */
  field: number;
}
function bar(_options: Something) {
}
bar({ field: 0 });`,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
					Line:      9,
					Column:    7,
					EndColumn: 12,
				},
			},
		},
		{
			Tsx: true,
			Code: `interface SomethingProps {
  /**
   * @deprecated
   */
  field: number;
}
function Foo(props: SomethingProps) {
}
const jsx = <Foo field={0} />;`,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
					Line:      9,
					Column:    18,
					EndColumn: 23,
				},
			},
		},
		{
			Code: `import { deprecatedVariable } from './deprecated';
void { deprecatedVariable };`,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
					Line:      2,
					Column:    8,
					EndColumn: 26,
				},
			},
		},
		{
			Code: `import { normalVariable } from './deprecated';
void { normalVariable };`,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
					Line:      2,
					Column:    8,
					EndColumn: 22,
				},
			},
		},
		{
			Code: `
class Base {
  /** @deprecated Use other. */
  method(): void {}
}
class Sub extends Base {
  override method(): void {}
}
new Sub().method();
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecatedWithReason",
					Line:      9,
					Column:    11,
					EndLine:   9,
					EndColumn: 17,
				},
			},
		},
		{
			Code: `
interface Base {
  /** @deprecated Use other. */
  value: number;
}
interface Override extends Base {
  value: number;
}
declare const override: Override;
override.value;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecatedWithReason",
					Line:      10,
					Column:    10,
					EndLine:   10,
					EndColumn: 15,
				},
			},
		},
		{
			Code: `import { deprecatedVariable } from './deprecated';
deprecatedVariable;`,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "deprecated",
				},
			},
		},
		{
			Code: `/** @deprecated Use replacementConst instead. */
const oldConst = 1;
/** @deprecated Use replacementLet instead. */
let oldLet: number = 1;
/** @deprecated Use replacementVar instead. */
var oldVar = 1;
oldConst;
oldLet;
oldVar;`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecatedWithReason", Line: 7},
				{MessageId: "deprecatedWithReason", Line: 8},
				{MessageId: "deprecatedWithReason", Line: 9},
			},
		},
		{
			Code: `import { constA, constMultiline, constTyped, letA, constReexported, constInline } from './variable-reasons';
constA;
constMultiline();
constTyped;
letA;
constReexported;
constInline;`,
			Files: map[string]string{
				"variable-reasons.ts": `/** @deprecated reason for constA */
export const constA = 1;
/**
 * @deprecated reason for constMultiline
 */
export const constMultiline = () => 1;
/** @deprecated reason for constTyped */
export const constTyped: number = 1;
/** @deprecated reason for letA */
export let letA = 1;
/** @deprecated reason for constReexported */
const constReexported = 1;
export { constReexported };
export const /** @deprecated reason for constInline */ constInline = 1;`,
			},
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecatedWithReason", Line: 2},
				{MessageId: "deprecatedWithReason", Line: 3},
				{MessageId: "deprecatedWithReason", Line: 4},
				{MessageId: "deprecatedWithReason", Line: 5},
				{MessageId: "deprecatedWithReason", Line: 6},
				{MessageId: "deprecatedWithReason", Line: 7},
			},
		},
		{
			Code: `/** @deprecated Statement reason. */
const /** @deprecated Inline reason. */ oldValue = 1;
oldValue;`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "deprecatedWithReason", Line: 3}},
		},
		{
			Code: `/** @deprecated Statement reason. */
const /** @deprecated */ oldValue = 1;
oldValue;`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "deprecated", Line: 3}},
		},
		{
			Code: `import value from './circular-deprecated';
export default value;
value;`,
			FileName: "file.ts",
			Files: map[string]string{
				"circular-deprecated.ts": "import value from './file';\n/** @deprecated */\nexport default value;",
			},
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecated", Line: 2},
				{MessageId: "deprecated", Line: 3},
			},
		},
		{
			Tsx: true,
			Code: `
/** @deprecated */
declare function Widget(props: { mode: 'old' }): JSX.Element;
declare function Widget(props: { mode: 'new' }): JSX.Element;
const a = <Widget mode="new" />;
const b = <Widget mode="old" />;
const c = <Widget mode="new"></Widget>;
const d = <Widget mode="old"></Widget>;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecated", Line: 6, Column: 12},
				{MessageId: "deprecated", Line: 8, Column: 12},
			},
		},
		{
			Code: `
function f(value: 'new'): void;
/** @deprecated Use the new overload. */
function f(value: 'old'): void;
function f(value: string): void {}
(f)('new');
(f)('old');
declare const obj: {
  m(value: 'new'): void;
  /** @deprecated */
  m(value: 'old'): void;
};
(obj.m)('new');
(obj.m)('old');
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecatedWithReason", Line: 7, Column: 2},
				{MessageId: "deprecated", Line: 14, Column: 6},
			},
		},
		{
			Code: `
interface Options {
  /** @deprecated Use ` + "`b`" + ` instead. */
  a?: string;
  b?: string;
}
declare function optional(options?: Options): void;
optional({ a: 'x' });
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecatedWithReason", Line: 8, Column: 12, EndColumn: 13},
			},
		},
		{
			Code: `
interface Options {
  /** @deprecated Use ` + "`b`" + ` instead. */
  a?: string;
  b?: string;
}
const x: Options | undefined = { a: 'x' };
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecatedWithReason", Line: 7, Column: 34, EndColumn: 35},
			},
		},
		{
			Code: `
interface Options {
  /** @deprecated Use ` + "`b`" + ` instead. */
  a?: string;
  b?: string;
}
const x: Options | { c: string } = { a: 'x' };
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecatedWithReason", Line: 7, Column: 38, EndColumn: 39},
			},
		},
		{
			Code: `
interface A {
  a?: string;
}
interface B {
  /** @deprecated Use ` + "`b`" + ` instead. */
  a?: string;
}
const x: A | B = { a: 'x' };
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecatedWithReason", Line: 9, Column: 20, EndColumn: 21},
			},
		},
		{
			Code: `
interface A {
  /** @deprecated Use ` + "`b`" + ` instead. */
  a?: string;
}
interface B {
  /** @deprecated Use ` + "`c`" + ` instead. */
  a?: string;
}
const x: A | B = { a: 'x' };
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecatedWithReason", Line: 10, Column: 20, EndColumn: 21},
			},
		},
		{
			Code: `
interface A {
  a?: string;
}
interface B {
  /** @deprecated Use ` + "`b`" + ` instead. */
  a?: string;
}
const x: A & B = { a: 'x' };
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecatedWithReason", Line: 9, Column: 20, EndColumn: 21},
			},
		},
		{
			Code: `
interface A {
  /** @deprecated Use ` + "`b`" + ` instead. */
  a?: string;
}
interface B {
  /** @deprecated Use ` + "`c`" + ` instead. */
  a?: string;
}
const x: A & B = { a: 'x' };
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecatedWithReason", Line: 10, Column: 20, EndColumn: 21},
			},
		},
		{
			Code: `
interface Options {
  /** @deprecated */
  a?: string;
}
declare const o: Options | undefined;
o?.['a'];
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecated", Line: 7, Column: 5, EndColumn: 8},
			},
		},
		{
			Tsx: true,
			Code: `
interface AProps {
  /** @deprecated Use ` + "`c`" + ` instead. */
  b?: string;
}

function A(props: AProps | { c: string }) {
  return <div />;
}

const a = <A b="" />;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecatedWithReason", Line: 11, Column: 14, EndColumn: 15},
			},
		},
		{
			Code: `
/** @deprecated Use replacement. */
const old = 1;
function f(x = old) { return x; }
class C {
  constructor(private y = old) {}
}
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecatedWithReason", Line: 4, Column: 16},
				{MessageId: "deprecatedWithReason", Line: 6, Column: 27},
			},
		},
		{
			Code: `
/** @deprecated Use a literal key. */
const key = 'x';
declare const obj: {
  /** @deprecated */
  x: number;
};
obj[key];
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecated", Line: 8, Column: 5},
			},
		},
		// Concise arrow function returning a bare deprecated identifier (#1582)
		{
			Code: `
/** @deprecated */
const dep = 1;
const f = () => dep;
const g = async () => dep;
const h = () => (dep);
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecated", Line: 4, Column: 17, EndColumn: 20},
				{MessageId: "deprecated", Line: 5, Column: 23, EndColumn: 26},
				{MessageId: "deprecated", Line: 6, Column: 18, EndColumn: 21},
			},
		},
		{
			Code: `
declare const obj: {
  /** @deprecated */
  dep: number;
};
const f = () => obj.dep;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecated", Line: 6, Column: 21, EndColumn: 24},
			},
		},
		{
			Code: `
interface P {
  /** @deprecated */
  dep: number;
}
const f = ({ dep }: P) => dep;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecated", Line: 6, Column: 14, EndColumn: 17},
			},
		},
		{
			Code: `
const f = (/** @deprecated */ dep: number) => dep;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecated", Line: 2, Column: 47, EndColumn: 50},
			},
		},
		{
			Code: `
/** @deprecated */
const dep = 1;
const f = (x = dep) => x;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecated", Line: 4, Column: 16, EndColumn: 19},
			},
		},
		// Destructuring rename, defaults, and nested patterns (#1583)
		{
			Code: `
declare const obj1: {
  /** @deprecated */
  a?: number;
  /** @deprecated */
  local?: number;
  /** @deprecated */
  fallback?: number;
};
const fallback = 1;
const { a: local = fallback } = obj1;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecated", Line: 11, Column: 9, EndColumn: 10},
			},
		},
		{
			Code: `
declare const obj1: {
  /** @deprecated */
  a?: number;
};
const { a: local } = obj1;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecated", Line: 6, Column: 9, EndColumn: 10},
			},
		},
		{
			Code: `
interface Obj {
  /** @deprecated */
  a?: number;
}
const fallback = 1;
function f({ a: local = fallback }: Obj) {
  return local;
}
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecated", Line: 7, Column: 14, EndColumn: 15},
			},
		},
		{
			Code: `
declare const obj: {
  ok?: number;
};
/** @deprecated */
const deprecatedFallback = 1;
const { ok = deprecatedFallback } = obj;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecated", Line: 7, Column: 14, EndColumn: 32},
			},
		},
		{
			Code: `
declare const obj: {
  /** @deprecated */
  a?: number;
};
/** @deprecated */
const deprecatedFallback = 1;
const { a = deprecatedFallback } = obj;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecated", Line: 8, Column: 9, EndColumn: 10},
				{MessageId: "deprecated", Line: 8, Column: 13, EndColumn: 31},
			},
		},
		{
			Code: `
declare const obj: {
  /** @deprecated */
  a?: number;
};
/** @deprecated */
const deprecatedFallback = 1;
const { a: local = deprecatedFallback } = obj;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecated", Line: 8, Column: 9, EndColumn: 10},
				{MessageId: "deprecated", Line: 8, Column: 20, EndColumn: 38},
			},
		},
		{
			Code: `
declare const arr: number[];
/** @deprecated */
const deprecatedFallback = 1;
const [x = deprecatedFallback] = arr;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecated", Line: 5, Column: 12, EndColumn: 30},
			},
		},
		{
			Code: `
declare const obj: {
  /** @deprecated */
  a: {
    /** @deprecated */
    b: number;
  };
};
const { a: { b } } = obj;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecated", Line: 9, Column: 9, EndColumn: 10},
				{MessageId: "deprecated", Line: 9, Column: 14, EndColumn: 15},
			},
		},
		{
			Code: `
declare const obj: {
  /** @deprecated */
  a?: {
    /** @deprecated */
    b?: number;
  };
};
const defaultA = { b: 1 };
const fallback = 2;
const { a: { b: localB = fallback } = defaultA } = obj;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecated", Line: 11, Column: 9, EndColumn: 10},
				{MessageId: "deprecated", Line: 11, Column: 14, EndColumn: 15},
			},
		},
		{
			Code: `
declare const obj: {
  a?: {
    /** @deprecated */
    b?: number;
  };
};
const { a: { b } = {} } = obj;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecated", Line: 8, Column: 14, EndColumn: 15},
			},
		},
		{
			Code: `
declare const obj: { a?: number };
/** @deprecated */
const deprecatedFallback = 1;
const { a: local = deprecatedFallback } = obj;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecated", Line: 5, Column: 20, EndColumn: 38},
			},
		},
		{
			Code: `
declare const obj: { a?: number };
/** @deprecated */
const deprecatedKey = 'a';
/** @deprecated */
const deprecatedFallback = 1;
const { [deprecatedKey]: local = deprecatedFallback } = obj;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecated", Line: 7, Column: 10, EndColumn: 23},
				{MessageId: "deprecated", Line: 7, Column: 34, EndColumn: 52},
			},
		},
		{
			Code: `
declare const obj: { 'a'?: number };
/** @deprecated */
const deprecatedFallback = 1;
const { 'a': local = deprecatedFallback } = obj;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecated", Line: 5, Column: 22, EndColumn: 40},
			},
		},
		{
			Code: `
interface Item {
  /** @deprecated */
  a?: number;
  /** @deprecated */
  local?: number;
  /** @deprecated */
  fallback?: number;
}
declare const items: Item[];
const fallback = 1;
for (const { a: local = fallback } of items) {
  void local;
}
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecated", Line: 12, Column: 14, EndColumn: 15},
			},
		},
		{
			Code: `
/** @deprecated */
const deprecatedFallback = 'x';
try {} catch ({ message: msg = deprecatedFallback }: any) {
  void msg;
}
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecated", Line: 4, Column: 32, EndColumn: 50},
			},
		},
		{
			Code: `
declare const obj: { a: number };
/** @deprecated */
const { a: local } = obj;
void local;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecated", Line: 5, Column: 6, EndColumn: 11},
			},
		},
		{
			Code: `
declare const arr: number[];
/** @deprecated */
const [x] = arr;
void x;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecated", Line: 5, Column: 6, EndColumn: 7},
			},
		},
		{
			Code: `
declare const obj: { ok: number; extra: number };
/** @deprecated */
const { ok, ...rest } = obj;
void rest;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecated", Line: 5, Column: 6, EndColumn: 10},
			},
		},
		{
			Code: `
declare const obj: {
  /** @deprecated */
  a: number;
  b: number;
};
/** @deprecated */
const { a, b } = obj;
void a;
void b;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecated", Line: 8, Column: 9, EndColumn: 10},
				{MessageId: "deprecated", Line: 9, Column: 6, EndColumn: 7},
				{MessageId: "deprecated", Line: 10, Column: 6, EndColumn: 7},
			},
		},
		{
			Code: `
async function probe() {
  const { val } = await import('./destructure-barrel');
  void val;
}
      `,
			Files: map[string]string{
				"destructure-origin.ts": "/** @deprecated */\nexport const val = 1;\n",
				"destructure-barrel.ts": "export { val } from './destructure-origin';\n",
			},
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecated", Line: 3, Column: 11, EndColumn: 14},
			},
		},
		// Private identifiers render with a single # (#1584)
		{
			Code: `
class C {
  /** @deprecated */
  #secret = 1;
  /** @deprecated Use #other. */
  #old() {}
  /** @deprecated */
  get #val() {
    return 1;
  }
  set #val(v: number) {}
  m() {
    this.#old();
    this.#val = this.#val;
    if (#secret in this) {
      return this.#secret;
    }
    return 0;
  }
}
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecatedWithReason", Line: 13, Column: 10, EndColumn: 14},
				{MessageId: "deprecated", Line: 14, Column: 10, EndColumn: 14},
				{MessageId: "deprecated", Line: 14, Column: 22, EndColumn: 26},
				{MessageId: "deprecated", Line: 15, Column: 9, EndColumn: 16},
				{MessageId: "deprecated", Line: 16, Column: 19, EndColumn: 26},
			},
		},
		// Element access deprecated overloads and non-matching allow (#1585)
		{
			Code: `
declare const obj: {
  /** @deprecated */
  fn(x: string): void;
  fn(x: number): void;
};
const key = 'fn';
obj['fn']('x');
(obj['fn'])('x');
obj[key]('x');
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecated", Line: 8, Column: 5, EndColumn: 9},
				{MessageId: "deprecated", Line: 9, Column: 6, EndColumn: 10},
				{MessageId: "deprecated", Line: 10, Column: 5, EndColumn: 8},
			},
		},
		{
			Code: `
interface Obj {
  /** @deprecated Use number overload. */
  fn?(x: string): void;
  fn?(x: number): void;
}
declare const obj: Obj | undefined;
obj?.['fn']?.('x');
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecatedWithReason", Line: 8, Column: 7, EndColumn: 11},
			},
		},
		{
			Code: `
class C {
  /** @deprecated */
  constructor(x: string);
  constructor(x: number);
  constructor(x: string | number) {}
}
const obj = { C };
new obj['C']('x');
new (obj['C'])('x');
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecated", Line: 9, Column: 9, EndColumn: 12},
				{MessageId: "deprecated", Line: 10, Column: 10, EndColumn: 13},
			},
		},
		{
			Code: `
declare const obj: {
  /** @deprecated */
  tag(strings: TemplateStringsArray, x: string): void;
  tag(strings: TemplateStringsArray, x: number): void;
};
obj['tag']` + "`${'x'}`" + `;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecated", Line: 7, Column: 5, EndColumn: 10},
			},
		},
		{
			Code: `
declare const obj: {
  /** @deprecated */
  fn: (x: number) => void;
};
obj['fn'](1);
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecated", Line: 6, Column: 5, EndColumn: 9},
			},
		},
		{
			Code: `
declare const obj: {
  cb: {
    /** @deprecated */
    (x: string): void;
    (x: number): void;
  };
};
obj['cb']('x');
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecated", Line: 9, Column: 5, EndColumn: 9},
			},
		},
		{
			Code: `
interface A {
  /** @deprecated Reason A */
  fn: (x: number) => void;
}
interface B {
  /** @deprecated Reason B */
  fn: (x: number) => void;
}
declare const obj: A | B;
obj['fn'](1);
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecatedWithReason", Line: 11, Column: 5, EndColumn: 9},
			},
		},
		{
			Code: `
interface Fn {
  /** @deprecated */
  (x: string): void;
  (x: number): void;
}
declare const dict: Record<string, Fn>;
dict['k']('x');
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecated", Line: 8, Column: 6, EndColumn: 9},
			},
		},
		{
			Code: `
interface Fn {
  /** @deprecated */
  (x: string): void;
  (x: number): void;
}
declare const dict: Record<string, Fn>;
dict['k']('x');
      `,
			Options: rule_tester.OptionsFromJSON[NoDeprecatedOptions](`{"allow": [{"from": "file", "name": "k"}]}`),
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecated", Line: 8, Column: 6, EndColumn: 9},
			},
		},
		{
			Code: `
interface Fn {
  /** @deprecated */
  (x: string): void;
  (x: number): void;
}
declare const dict: Record<string, Fn>;
dict['k']('x');
      `,
			Options: rule_tester.OptionsFromJSON[NoDeprecatedOptions](`{"allow": ["other"]}`),
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecated", Line: 8, Column: 6, EndColumn: 9},
			},
		},
		{
			Code: `
interface Foo {
  /** @deprecated */
  bar: number;
}
declare const f: Foo;
f['bar'];
      `,
			Options: rule_tester.OptionsFromJSON[NoDeprecatedOptions](`{"allow": [{"from": "file", "name": "other"}]}`),
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecated", Line: 7, Column: 3, EndColumn: 8},
			},
		},
		{
			Code: `
'abc'['substr'](0, 1);
      `,
			Options: rule_tester.OptionsFromJSON[NoDeprecatedOptions](`{"allow": [{"from": "file", "name": "substr"}]}`),
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecatedWithReason", Line: 2, Column: 7, EndColumn: 15},
			},
		},
		{
			Code: `
import type { Foo } from './element-access-allow';
declare const f: Foo;
f['bar'];
      `,
			Files: map[string]string{
				"element-access-allow.ts": "export interface Foo {\n  /** @deprecated */\n  bar: number;\n}\n",
			},
			Options: rule_tester.OptionsFromJSON[NoDeprecatedOptions](`{"allow": [{"from": "file", "path": "./file.ts", "name": "bar"}]}`),
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecated", Line: 4, Column: 3, EndColumn: 8},
			},
		},
		{
			Code: `
import * as barrel from './element-access-barrel';
barrel['fn']();
barrel['val'];
      `,
			Files: map[string]string{
				"element-access-origin.ts": "/** @deprecated */\nexport function fn() {}\n/** @deprecated */\nexport const val = 1;\n",
				"element-access-barrel.ts": "export { fn, val } from './element-access-origin';\n",
			},
			Options: rule_tester.OptionsFromJSON[NoDeprecatedOptions](`{"allow": [{"from": "file", "path": "./element-access-barrel.ts", "name": ["fn", "val"]}]}`),
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecated", Line: 3, Column: 8, EndColumn: 12},
				{MessageId: "deprecated", Line: 4, Column: 8, EndColumn: 13},
			},
		},
		{
			Code: `
declare function definePlain<T extends Record<string, unknown>>(fields: T): T;
declare function defineUnion<T extends Record<string, unknown>>(
  fields: T | { fields: T },
): T;

const plain = definePlain({
  /** @deprecated Use ` + "`current`" + ` instead. */
  old: 1,
  current: 2,
});
const union = defineUnion({
  /** @deprecated Use ` + "`current`" + ` instead. */
  old: 1,
  current: 2,
});

void plain.old;
void union.old;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecatedWithReason", Line: 18, Column: 12, EndColumn: 15},
				{MessageId: "deprecatedWithReason", Line: 19, Column: 12, EndColumn: 15},
			},
		},
		{
			Code: `
interface Target {
  /** @deprecated External reason. */
  old?: number;
}

const x: Target = {
  /** @deprecated Local note. */
  old: 1,
};

declare function extendTarget<T extends Record<string, unknown>>(
  fields: Target & T,
): Target & T;

export const extendedTarget = extendTarget({
  /** @deprecated Local note. */
  old: 1,
});

const old = 1;
export const shorthandTarget: Target = {
  /** @deprecated Local note. */
  old,
};
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecatedWithReason", Line: 9, Column: 3, EndColumn: 6},
				{MessageId: "deprecatedWithReason", Line: 18, Column: 3, EndColumn: 6},
				{MessageId: "deprecatedWithReason", Line: 24, Column: 3, EndColumn: 6},
			},
		},
		{
			Code: `
interface Legacy {
  /** @deprecated Use ` + "`status`" + ` instead. */
  code: number;
  name: string;
}

declare const legacy: Legacy;
declare function each<T>(cases: readonly T[]): T;

export const assignableFirst = each([legacy, { code: 500, name: 'a' }]);
export const assignableSecond = each([{ code: 500, name: 'a' }, legacy]);
export const assignableMultiple = each([legacy, { code: 400, name: 'a' }, { code: 500, name: 'b' }]);

interface Target {
  /** @deprecated From Target. */
  old?: number;
}
interface Other extends Target {
  /** @deprecated From Other. */
  code: number;
  name: string;
}
declare const other: Other;
declare function extendTargetEach<T>(items: readonly (Target & T)[]): T;

export const intersectionFirst = extendTargetEach([other, { old: 1, code: 500 }]);
export const intersectionSecond = extendTargetEach([{ old: 1, code: 500 }, other]);
export const intersectionMultiple = extendTargetEach([other, { old: 1, code: 400 }, { old: 2, code: 500 }]);

declare function extendUnion<T>(fields: (Target & T) | { fields: T }): T;
export const intersectionUnion = extendUnion({
  /** @deprecated Local note. */
  old: 1,
});

/** @deprecated Local var. */
const code = 500;
export const shorthandDeprecatedVar = each([legacy, { code }]);

const deprecatedShape = {
  /** @deprecated Old shape. */
  code: 400,
};
export const fromDeprecatedShape: typeof deprecatedShape = { code: 500 };

declare function definePlain<T>(fields: T): T;
const definedShape = definePlain({
  /** @deprecated Old defined. */
  code: 400,
});
export const fromDefinedShape: typeof definedShape = { code: 500 };

export const externalDeprecatedSibling = each([legacy, deprecatedShape, { code: 500 }]);

declare function applyTo<T>(target: T, patch: Partial<T>): T;
export const applied = applyTo(
  {
    /** @deprecated From target. */
    old: 1,
    name: 'a',
  },
  { old: 2 },
);

declare function replace<T, K extends keyof T>(target: T, key: K, replacement: T[K]): void;
replace(
  {
    entry: {
      /** @deprecated Use current. */
      old: 1,
    },
  },
  'entry',
  { old: 2 },
);

declare function eachLegacy<T>(cases: readonly (Legacy | T)[]): T;
export const explicitUnionLegacyBoth = eachLegacy([
  { code: 400, name: 'a' },
  { code: 500, name: 'b' },
]);
export const explicitUnionLegacyMixed = eachLegacy([
  { code: 400, name: 'a' },
  { code: 500 },
]);
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecatedWithReason", Line: 11, Column: 48, EndColumn: 52},
				{MessageId: "deprecatedWithReason", Line: 12, Column: 41, EndColumn: 45},
				{MessageId: "deprecatedWithReason", Line: 13, Column: 51, EndColumn: 55},
				{MessageId: "deprecatedWithReason", Line: 13, Column: 77, EndColumn: 81},
				{MessageId: "deprecatedWithReason", Line: 27, Column: 61, EndColumn: 64},
				{MessageId: "deprecatedWithReason", Line: 28, Column: 55, EndColumn: 58},
				{MessageId: "deprecatedWithReason", Line: 29, Column: 64, EndColumn: 67},
				{MessageId: "deprecatedWithReason", Line: 29, Column: 87, EndColumn: 90},
				{MessageId: "deprecatedWithReason", Line: 34, Column: 3, EndColumn: 6},
				{MessageId: "deprecatedWithReason", Line: 39, Column: 55, EndColumn: 59},
				{MessageId: "deprecatedWithReason", Line: 45, Column: 62, EndColumn: 66},
				{MessageId: "deprecatedWithReason", Line: 52, Column: 56, EndColumn: 60},
				{MessageId: "deprecatedWithReason", Line: 54, Column: 75, EndColumn: 79},
				{MessageId: "deprecatedWithReason", Line: 63, Column: 5, EndColumn: 8},
				{MessageId: "deprecatedWithReason", Line: 75, Column: 5, EndColumn: 8},
				{MessageId: "deprecatedWithReason", Line: 80, Column: 5, EndColumn: 9},
				{MessageId: "deprecatedWithReason", Line: 81, Column: 5, EndColumn: 9},
				{MessageId: "deprecatedWithReason", Line: 84, Column: 5, EndColumn: 9},
			},
		},
	})
}

func TestNoDeprecatedShorthandAllowanceSources(t *testing.T) {
	t.Parallel()
	const code = `import { deprecatedValue } from './deprecated';
void { deprecatedValue };`
	files := map[string]string{
		"deprecated.ts": "/** @deprecated */\nexport const deprecatedValue = 1;",
	}
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.minimal.json", t, &NoDeprecatedRule, []rule_tester.ValidTestCase{{
		Code:    code,
		Files:   files,
		Options: rule_tester.OptionsFromJSON[NoDeprecatedOptions](`{"allow":[{"from":"file","path":"./deprecated.ts","name":"deprecatedValue"}]}`),
	}}, []rule_tester.InvalidTestCase{
		{
			Code:    code,
			Files:   files,
			Options: rule_tester.OptionsFromJSON[NoDeprecatedOptions](`{"allow":[{"from":"file","path":"./file.ts","name":"deprecatedValue"}]}`),
			Errors:  []rule_tester.InvalidTestCaseError{{MessageId: "deprecated", Line: 2}},
		},
		{
			Code:    code,
			Files:   files,
			Options: rule_tester.OptionsFromJSON[NoDeprecatedOptions](`{"allow":[{"from":"file","path":"./missing.ts","name":"deprecatedValue"}]}`),
			Errors:  []rule_tester.InvalidTestCaseError{{MessageId: "deprecated", Line: 2}},
		},
	})
}

func TestNoDeprecatedDestructuredAllowanceSources(t *testing.T) {
	t.Parallel()
	const code = `async function probe() {
  const { deprecatedValue } = await import('./deprecated');
}`
	files := map[string]string{
		"deprecated.ts": "/** @deprecated */\nexport const deprecatedValue = 1;",
	}
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.minimal.json", t, &NoDeprecatedRule, []rule_tester.ValidTestCase{
		{
			Code:    code,
			Files:   files,
			Options: rule_tester.OptionsFromJSON[NoDeprecatedOptions](`{"allow":[{"from":"file","path":"./deprecated.ts","name":"deprecatedValue"}]}`),
		},
		{
			Code: `async function probe() {
  const { deprecatedValue: renamed } = await import('./deprecated');
}`,
			Files:   files,
			Options: rule_tester.OptionsFromJSON[NoDeprecatedOptions](`{"allow":[{"from":"file","path":"./deprecated.ts","name":"deprecatedValue"}]}`),
		},
	}, []rule_tester.InvalidTestCase{
		{
			Code:    code,
			Files:   files,
			Options: rule_tester.OptionsFromJSON[NoDeprecatedOptions](`{"allow":[{"from":"file","path":"./file.ts","name":"deprecatedValue"}]}`),
			Errors:  []rule_tester.InvalidTestCaseError{{MessageId: "deprecated", Line: 2}},
		},
		{
			Code:    code,
			Files:   files,
			Options: rule_tester.OptionsFromJSON[NoDeprecatedOptions](`{"allow":[{"from":"file","path":"./missing.ts","name":"deprecatedValue"}]}`),
			Errors:  []rule_tester.InvalidTestCaseError{{MessageId: "deprecated", Line: 2}},
		},
	})
}

func TestNoDeprecatedSelfDeclaredAllowanceSources(t *testing.T) {
	t.Parallel()
	const singleCode = `import type { Target } from './legacy';
declare function extendTarget<T extends Record<string, unknown>>(fields: Target & T): Target & T;
export const extended = extendTarget({
  /** @deprecated Local note. */
  old: 1,
});`
	const multiCode = `import type { Target } from './legacy';
declare function extend<T>(values: readonly (Target & T)[]): T;
export const extended = extend([
  { old: 1, code: 400 },
  { old: 2, code: 500 },
]);`
	const inheritedIntersectionCode = `import type { Patch } from './patch';
import type { Derived } from './derived';
export const data: Patch & Derived = { old: 1 };
export const reversed: Derived & Patch = { old: 2 };`
	const inheritDocIntersectionCode = `import type { InheritDirect } from './inherit-direct';
import type { Derived } from './derived';
export const ab: InheritDirect & Derived = { old: 1 };
export const ba: Derived & InheritDirect = { old: 2 };`
	const sharedBaseIntersectionCode = `import type { InheritCommon } from './inherit-common';
import type { DerivedCommonOther } from './derived-common-other';
export const ab: InheritCommon & DerivedCommonOther = { old: 1 };
export const ba: DerivedCommonOther & InheritCommon = { old: 2 };`
	const multiUnionCode = `import type { First } from './first';
import type { Second } from './second';
declare function each<T>(values: readonly (First | Second | T)[]): T;
export const items = each([{ old: 1 }, { old: 2 }]);`
	const namedUnionCode = `import type { Config } from './config';
export const value: Config = { old: 1 };`
	const dualIntersectionCode = `import type { First } from './first';
import type { Second } from './second';
export const firstThenSecond: First & Second = { old: 1 };
export const secondThenFirst: Second & First = { old: 2 };`
	const barrelReexportCode = `export const value: typeof import('./barrel') = { old: 1 };`
	const barrelIntersectionCode = `declare function extendBarrel<T>(fields: typeof import('./barrel') & T): T;
export const explicitInter: typeof import('./barrel') & { old: number } = { old: 2 };
export const genericInter = extendBarrel({ old: 3 });`
	const inheritedTriadCode = `import type { DerivedA } from './derived-a';
import type { DerivedB } from './derived-b';
import type { DerivedC } from './derived-c';
export const abc: DerivedA & DerivedB & DerivedC = { old: 1 };
export const cba: DerivedC & DerivedB & DerivedA = { old: 2 };`
	files := map[string]string{
		"legacy.ts":               "export interface Target {\n  /** @deprecated External reason. */\n  old?: number;\n}",
		"patch.ts":                "export interface Patch {\n  /** @deprecated Patch reason. */\n  old?: number;\n}",
		"base.ts":                 "export interface Base {\n  /** @deprecated Base reason. */\n  old?: number;\n}",
		"derived.ts":              "import type { Base } from './base';\nexport interface Derived extends Base {\n  old?: number;\n}",
		"inherit-direct.ts":       "import type { Base } from './base';\nexport interface InheritDirect extends Base {\n  /** @inheritDoc @deprecated Direct reason. */\n  old?: number;\n}",
		"common.ts":               "export interface Common {\n  old: number;\n}",
		"other.ts":                "export interface Other {\n  /** @deprecated Other reason. */\n  old: number;\n}",
		"inherit-common.ts":       "import type { Common } from './common';\nexport interface InheritCommon extends Common {\n  /** @inheritDoc @deprecated A reason. */\n  old: number;\n}",
		"derived-common-other.ts": "import type { Common } from './common';\nimport type { Other } from './other';\nexport interface DerivedCommonOther extends Common, Other {\n  old: number;\n}",
		"derived-a.ts":            "import type { Base } from './base';\nexport interface DerivedA extends Base {\n  old?: number;\n}",
		"derived-b.ts":            "import type { Base } from './base';\nexport interface DerivedB extends Base {\n  old?: number;\n}",
		"derived-c.ts":            "import type { Base } from './base';\nexport interface DerivedC extends Base {\n  old?: number;\n}",
		"first.ts":                "export interface First {\n  /** @deprecated First reason. */\n  old?: number;\n}",
		"second.ts":               "export interface Second {\n  /** @deprecated Second reason. */\n  old?: number;\n}",
		"config.ts":               "import type { Target } from './legacy';\nexport type Config = Target | { current: number };",
		"origin.ts":               "/** @deprecated Origin reason. */\nexport const old: number = 1;",
		"barrel.ts":               "export { old } from './origin';",
	}
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.minimal.json", t, &NoDeprecatedRule, []rule_tester.ValidTestCase{
		{
			Code:    singleCode,
			Files:   files,
			Options: rule_tester.OptionsFromJSON[NoDeprecatedOptions](`{"allow":[{"from":"file","path":"./legacy.ts","name":"old"}]}`),
		},
		{
			Code:    multiCode,
			Files:   files,
			Options: rule_tester.OptionsFromJSON[NoDeprecatedOptions](`{"allow":[{"from":"file","path":"./legacy.ts","name":"old"}]}`),
		},
		{
			Code:    inheritedIntersectionCode,
			Files:   files,
			Options: rule_tester.OptionsFromJSON[NoDeprecatedOptions](`{"allow":[{"from":"file","path":"./patch.ts","name":"old"}]}`),
		},
		{
			Code:    multiUnionCode,
			Files:   files,
			Options: rule_tester.OptionsFromJSON[NoDeprecatedOptions](`{"allow":[{"from":"file","path":"./first.ts","name":"old"},{"from":"file","path":"./second.ts","name":"old"}]}`),
		},
		{
			Code:    namedUnionCode,
			Files:   files,
			Options: rule_tester.OptionsFromJSON[NoDeprecatedOptions](`{"allow":["Config"]}`),
		},
		{
			Code:    namedUnionCode,
			Files:   files,
			Options: rule_tester.OptionsFromJSON[NoDeprecatedOptions](`{"allow":[{"from":"file","path":"./config.ts","name":"Config"}]}`),
		},
		{
			Code:    dualIntersectionCode,
			Files:   files,
			Options: rule_tester.OptionsFromJSON[NoDeprecatedOptions](`{"allow":[{"from":"file","path":"./first.ts","name":"old"},{"from":"file","path":"./second.ts","name":"old"}]}`),
		},
		{
			Code:    barrelReexportCode,
			Files:   files,
			Options: rule_tester.OptionsFromJSON[NoDeprecatedOptions](`{"allow":[{"from":"file","path":"./origin.ts","name":"old"}]}`),
		},
		{
			Code:    barrelIntersectionCode,
			Files:   files,
			Options: rule_tester.OptionsFromJSON[NoDeprecatedOptions](`{"allow":[{"from":"file","path":"./origin.ts","name":"old"}]}`),
		},
		{
			Code:    inheritedTriadCode,
			Files:   files,
			Options: rule_tester.OptionsFromJSON[NoDeprecatedOptions](`{"allow":[{"from":"file","path":"./derived-a.ts","name":"old"},{"from":"file","path":"./derived-b.ts","name":"old"},{"from":"file","path":"./derived-c.ts","name":"old"}]}`),
		},
		{
			Code:    inheritDocIntersectionCode,
			Files:   files,
			Options: rule_tester.OptionsFromJSON[NoDeprecatedOptions](`{"allow":[{"from":"file","path":"./inherit-direct.ts","name":"old"},{"from":"file","path":"./derived.ts","name":"old"}]}`),
		},
		{
			Code:    sharedBaseIntersectionCode,
			Files:   files,
			Options: rule_tester.OptionsFromJSON[NoDeprecatedOptions](`{"allow":[{"from":"file","path":"./inherit-common.ts","name":"old"}]}`),
		},
	}, []rule_tester.InvalidTestCase{
		{
			Code:    singleCode,
			Files:   files,
			Options: rule_tester.OptionsFromJSON[NoDeprecatedOptions](`{"allow":[{"from":"file","path":"./file.ts","name":"old"}]}`),
			Errors:  []rule_tester.InvalidTestCaseError{{MessageId: "deprecatedWithReason", Line: 5, Column: 3, EndColumn: 6}},
		},
		{
			Code:    multiCode,
			Files:   files,
			Options: rule_tester.OptionsFromJSON[NoDeprecatedOptions](`{"allow":[{"from":"file","path":"./file.ts","name":"old"}]}`),
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecatedWithReason", Line: 4, Column: 5, EndColumn: 8},
				{MessageId: "deprecatedWithReason", Line: 5, Column: 5, EndColumn: 8},
			},
		},
		{
			Code:    multiUnionCode,
			Files:   files,
			Options: rule_tester.OptionsFromJSON[NoDeprecatedOptions](`{"allow":[{"from":"file","path":"./first.ts","name":"old"}]}`),
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecatedWithReason", Line: 4, Column: 30, EndColumn: 33},
				{MessageId: "deprecatedWithReason", Line: 4, Column: 42, EndColumn: 45},
			},
		},
		{
			Code:    dualIntersectionCode,
			Files:   files,
			Options: rule_tester.OptionsFromJSON[NoDeprecatedOptions](`{"allow":[{"from":"file","path":"./first.ts","name":"old"}]}`),
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecatedWithReason", Line: 3, Column: 50, EndColumn: 53},
				{MessageId: "deprecatedWithReason", Line: 4, Column: 50, EndColumn: 53},
			},
		},
		{
			Code:    barrelReexportCode,
			Files:   files,
			Options: rule_tester.OptionsFromJSON[NoDeprecatedOptions](`{"allow":[{"from":"file","path":"./barrel.ts","name":"old"}]}`),
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecatedWithReason", Line: 1, Column: 51, EndColumn: 54},
			},
		},
		{
			Code:  barrelIntersectionCode,
			Files: files,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecatedWithReason", Line: 2, Column: 77, EndColumn: 80},
				{MessageId: "deprecatedWithReason", Line: 3, Column: 44, EndColumn: 47},
			},
		},
		{
			Code:    barrelIntersectionCode,
			Files:   files,
			Options: rule_tester.OptionsFromJSON[NoDeprecatedOptions](`{"allow":[{"from":"file","path":"./barrel.ts","name":"old"}]}`),
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecatedWithReason", Line: 2, Column: 77, EndColumn: 80},
				{MessageId: "deprecatedWithReason", Line: 3, Column: 44, EndColumn: 47},
			},
		},
		{
			Code:    inheritedTriadCode,
			Files:   files,
			Options: rule_tester.OptionsFromJSON[NoDeprecatedOptions](`{"allow":[{"from":"file","path":"./derived-a.ts","name":"old"},{"from":"file","path":"./derived-b.ts","name":"old"}]}`),
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecatedWithReason", Line: 4, Column: 54, EndColumn: 57},
				{MessageId: "deprecatedWithReason", Line: 5, Column: 54, EndColumn: 57},
			},
		},
		{
			Code:    inheritDocIntersectionCode,
			Files:   files,
			Options: rule_tester.OptionsFromJSON[NoDeprecatedOptions](`{"allow":[{"from":"file","path":"./inherit-direct.ts","name":"old"}]}`),
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecatedWithReason", Line: 3, Column: 46, EndColumn: 49},
				{MessageId: "deprecatedWithReason", Line: 4, Column: 46, EndColumn: 49},
			},
		},
		{
			Code:    inheritDocIntersectionCode,
			Files:   files,
			Options: rule_tester.OptionsFromJSON[NoDeprecatedOptions](`{"allow":[{"from":"file","path":"./derived.ts","name":"old"}]}`),
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecatedWithReason", Line: 3, Column: 46, EndColumn: 49},
				{MessageId: "deprecatedWithReason", Line: 4, Column: 46, EndColumn: 49},
			},
		},
		{
			Code:  sharedBaseIntersectionCode,
			Files: files,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "deprecatedWithReason", Line: 3, Column: 57, EndColumn: 60},
				{MessageId: "deprecatedWithReason", Line: 4, Column: 57, EndColumn: 60},
			},
		},
	})
}
