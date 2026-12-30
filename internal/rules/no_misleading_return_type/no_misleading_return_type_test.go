package no_misleading_return_type

import (
	"strings"
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestCapturedVariableWrites(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.minimal.json", t, &NoMisleadingReturnTypeRule, []rule_tester.ValidTestCase{
		{Code: `
function getValue(): string | null {
  let value: string | null = 'ready';
  function clear() {
    (value as string | null) = null;
  }
  clear();
  return value;
}
`},
		{Code: `
function getValue(): string | null {
  let value: string | null = 'initial';
  class Reset {
    field = (value = null);
  }
  new Reset();
  return value;
}
`},
		{Code: `
function getStatus(): 'idle' | 'busy' {
  let status: 'idle' | 'busy' = 'idle';
  class Task {
    static { status = 'busy'; }
  }
  return status;
}
`},
	}, []rule_tester.InvalidTestCase{
		{Code: `function register(name: string | null): string | null {
  name ??= 'read';
  const handlers = {
    [name](): string | null { return 'value'; },
  };
  return name;
}
`, Errors: []rule_tester.InvalidTestCaseError{
			{Line: 1, Column: 50, EndLine: 1, EndColumn: 54, MessageId: "unnecessaryType"},
			{Line: 4, Column: 24, EndLine: 4, EndColumn: 28, MessageId: "unnecessaryType"},
		}},
		{Code: `function register(name: string | null) {
  function clear() { name = null; }
  const handlers = {
    get [name === null ? 'fallback' : name](): string | null { return 'value'; },
  };
}
`, Errors: []rule_tester.InvalidTestCaseError{
			{Line: 4, Column: 57, EndLine: 4, EndColumn: 61, MessageId: "unnecessaryType"},
		}},
		{Code: `function getValue(value: number | null): number | null {
  value ??= 1;
  enum Status { Ready = value }
  type Result = { value: typeof value };
  return value;
}
`, Errors: []rule_tester.InvalidTestCaseError{
			{Line: 1, Column: 51, EndLine: 1, EndColumn: 55, MessageId: "unnecessaryType"},
		}},
		{Code: `function getValue(value: string | null): string | null {
  value ??= 'ready';
  class Result { field?: typeof value }
  return value;
}
`, Errors: []rule_tester.InvalidTestCaseError{
			{Line: 1, Column: 51, EndLine: 1, EndColumn: 55, MessageId: "unnecessaryType"},
		}},
		{Code: `function getValue(value: number | null): number | null {
  value ??= 1;
  type Result = { [key: string]: typeof value };
  return value;
}
`, Errors: []rule_tester.InvalidTestCaseError{
			{Line: 1, Column: 51, EndLine: 1, EndColumn: 55, MessageId: "unnecessaryType"},
		}},
	})
}

func TestClassOverloads(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.minimal.json", t, &NoMisleadingReturnTypeRule, []rule_tester.ValidTestCase{
		{Code: `declare const key: 'read';
class Store {
  read(arg: 'empty'): null;
  read(arg: 'full'): string;
  [key](arg: string): string | null {
    if (arg === 'empty') throw new Error();
    return 'ok';
  }
}`},
		{Code: `
class Values {
  static read(): string;
  static read() { return 'value'; }
  read(): string | null { return 'value'; }
}
`},
		{Code: `
const key = ' value '.trim();
class Values {
  [key](): string;
  [key]() { return 'value'; }
  static get value(): string | null { return 'value'; }
}
`},
		{Code: `
class Values {
  static read(): string;
  static read() { return 'value'; }
  #read(): string | null { return 'value'; }
}
`},
		{Code: `
class Values {
  constructor();
  constructor() {}
  ['constructor'](): string | null { return 'value'; }
}
`},
		{Code: `
const iterator = Symbol.iterator;
class Values {
  static [iterator](): string;
  static [iterator]() { return 'value'; }
  [Symbol.iterator](): string | null { return 'value'; }
}
`},
	}, []rule_tester.InvalidTestCase{
		{Code: `
class Values {
  static read(): string;
  static read() { return 'value'; }
  read = (): string | null => 'value';
  other(): string | null { return 'value'; }
}
`, Errors: []rule_tester.InvalidTestCaseError{
			{Line: 5, Column: 23, EndLine: 5, EndColumn: 27, MessageId: "unnecessaryType"},
			{Line: 6, Column: 21, EndLine: 6, EndColumn: 25, MessageId: "unnecessaryType"},
		}},
		{Code: `
class Values {
  static [Symbol.iterator](): string;
  static [Symbol.iterator]() { return 'value'; }
  [Symbol.asyncIterator](): string | null { return 'value'; }
}
`, Errors: []rule_tester.InvalidTestCaseError{
			{Line: 5, Column: 38, EndLine: 5, EndColumn: 42, MessageId: "unnecessaryType"},
		}},
		{Code: `
const keys = { value: 'read', other: 'other', enabled: true } as const;
class Values {
  static [keys.value](): string;
  static [keys.value]() { return 'value'; }
  read(): string | null { return 'value'; }
  [keys.other](): string | null { return 'value'; }
}
`, Errors: []rule_tester.InvalidTestCaseError{
			{Line: 7, Column: 28, EndLine: 7, EndColumn: 32, MessageId: "unnecessaryType"},
		}},
		{Code: `
abstract class Values {
  abstract read(): string;
  #read(): string | null { return 'value'; }
}
`, Errors: []rule_tester.InvalidTestCaseError{
			{Line: 4, Column: 21, EndLine: 4, EndColumn: 25, MessageId: "unnecessaryType"},
		}},
		{Code: `
const read = Symbol.for('read');
const other = Symbol.for('other');
class Values {
  static [read](): string;
  static [read]() { return 'value'; }
  [other](): string | null { return 'value'; }
}
`, Errors: []rule_tester.InvalidTestCaseError{
			{Line: 7, Column: 23, EndLine: 7, EndColumn: 27, MessageId: "unnecessaryType"},
		}},
		{Code: `
const keys = Object.freeze({ read: 'read', write: 'write' } as const);
class Store {
  static [keys.read](): string;
  static [keys.read]() { return 'value'; }
  read(): string | null { return 'value'; }
  [keys.write](): string | null { return 'value'; }
}
`, Errors: []rule_tester.InvalidTestCaseError{
			{Line: 7, Column: 28, EndLine: 7, EndColumn: 32, MessageId: "unnecessaryType"},
		}},
	})
}

func TestComputedIndexKeys(t *testing.T) {
	t.Parallel()
	const values = "declare const values: { id: string; [key: string]: string };\n"
	const getValue = "function getValue(): string | undefined { return values[keys.value]; }\n"
	const lookup = values + "const keys = { value: 'id' };\n" + getValue
	valid := []rule_tester.ValidTestCase{
		{Code: values + `function read(): string | undefined { return values['\ud800id'.slice(3)]; }`},
		{Code: `declare const values: { 3: string; [key: number]: string };
function read(): string | undefined { return values['\ud800'.length]; }`},
		{Code: values + "const keys = Object.seal({ value: 'id' }); keys.value = 'other';\n" + getValue},
		{Code: values + `const keys = ['id', 'other'];
keys.shift();
function getValue(): string | undefined { return values[keys[0]]; }`},
		{Code: values + `const keys = [{ value: 'id' }];
function getValue(i: number): string | undefined {
  keys[i].value = 'missing';
  return values[keys[0].value];
}`},
		{Code: values + `function getValue(String: (s: string) => string): string | undefined {
  return values[String('id')];
}`},
		{Code: values + `function getValue(Object: { freeze(s: string): string }): string | undefined {
  return values[Object.freeze('id')];
}`},
		{Code: values + `const keys = { ['__proto__']: 'id' };
function getValue(): string | undefined { return values[keys['__proto__']]; }`},
		{Code: values + `function viaAlias(): string | undefined {
  const key = { value: 'id' };
  const alias = key;
  alias.value = 'missing';
  return values[key.value];
}`},
	}
	for _, write := range []string{
		"keys!.value = 'missing';",
		"const alias = keys; alias.value = 'missing';",
		"const { ref } = { ref: keys }; ref.value = 'missing';",
		"const [ref] = [keys]; ref.value = 'missing';",
		"const { ref } = { ref: keys }; const alias = ref; alias.value = 'missing';",
		"let alias = keys; alias.value = 'missing'; alias = { value: 'id' };",
		"let alias: typeof keys; alias = keys; alias.value = 'missing';",
		"const box = { keys, other: Math.random() }; box.keys.value = 'missing';",
		"declare const i: number; const list = [keys, { value: 'id' }]; list[i].value = 'missing';",
		"const list = [{ value: 'id' }, keys]; list.reverse(); list[0].value = 'missing';",
		"const box = { ref: { value: 'id' } }; box.ref = keys; box.ref.value = 'missing';",
		"declare const flag: boolean; const ref = flag ? keys : { value: 'id' }; ref.value = 'missing';",
		"function ref() { return keys; } ref().value = 'missing';",
		"function pass(k: typeof keys) { return k; } pass(keys).value = 'missing';",
		"const set: (k: typeof keys) => void = k => { k.value = 'missing'; }; set(keys);",
		"function set(k: typeof keys) { k.value = 'missing'; } set.call(null, keys);",
		"function set(k: typeof keys) { k.value = 'missing'; } set.apply(null, [keys]);",
		"function set(this: typeof keys) { this.value = 'missing'; } set.call(keys);",
		"function pass(k: typeof keys) { return k; } pass.apply(null, [keys]).value = 'missing';",
		"function set(...items: (typeof keys)[]) { items.shift(); items.at(0)!.value = 'missing'; } set({ value: 'id' }, keys);",
		"const box = { get key() { return keys; } }; box.key.value = 'missing';",
		"[keys].forEach(k => { k.value = 'missing'; });",
		"[keys].at(0)!.value = 'missing';",
		"[keys].pop()!.value = 'missing';",
		"[keys].map(k => k)[0].value = 'missing';",
		"function set(...args: (typeof keys)[]) { args[1].value = 'missing'; } set({ value: 'id' }, keys);",
		"function set(k: typeof keys) { k.value = 'missing'; } set(...[keys] as const);",
		"function set(k: typeof keys): void; function set(k: typeof keys) { k.value = 'missing'; } set(keys);",
		"let a = keys; const b = a; a = b; a.value = 'missing';",
		"const [ref] = [keys]; Object.assign(ref, { value: 'missing' });",
		"function set(k: typeof keys) { const ref = k; ref.value = 'missing'; } set(keys);",
		"const method = 'assign'; Object[method](keys, { value: 'missing' });",
		"const assign = Object.assign; assign(keys, { value: 'missing' });",
		"Reflect.set(keys, 'value', 'missing');",
		"function set(k: typeof keys) { k.value = 'missing'; } set(keys);",
	} {
		valid = append(valid, rule_tester.ValidTestCase{Code: lookup + write})
	}
	for _, alias := range []string{"Object.seal(keys.nested)", "({ ...keys }).nested"} {
		valid = append(valid, rule_tester.ValidTestCase{Code: values + `const keys = { nested: { value: 'id' } };
const alias = ` + alias + `;
alias.value = 'missing';
function getValue(): string | undefined { return values[keys.nested.value]; }`})
	}
	// The index is 0, but evaluating it requires an oversized intermediate string.
	half := "const half = '" + strings.Repeat("0", maxKeyBytes/2) + "';\n"
	for _, expr := range []string{"half + half + '0'", "`${half}${half}0`"} {
		valid = append(valid, rule_tester.ValidTestCase{Code: half + `declare const values: { 0: string; [key: number]: string };
function getValue(): string | undefined { return values[+(` + expr + `)]; }`})
	}
	invalid := []rule_tester.InvalidTestCase{
		{Code: `
declare const values: { id: string; [key: string]: string };
const keys = { value: 'id', fallback: null } as const;
const names = ['id'] as const;
function getByName(): string | undefined {
  return values[keys['value']];
}
function getByIndex(): string | undefined {
  return values[names[0]];
}
`, Errors: []rule_tester.InvalidTestCaseError{
			{Line: 5, Column: 32, EndLine: 5, EndColumn: 41, MessageId: "unnecessaryType"},
			{Line: 8, Column: 33, EndLine: 8, EndColumn: 42, MessageId: "unnecessaryType"},
		}},
		{Code: `
declare const values: { 0: string; name: string; [key: string]: string };
const defaults = { id: 0 };
const nameKey = 'NAME';
const keys = { ...defaults, nameKey };
function getValue(byName: boolean): string | undefined {
  return byName ? values[keys.nameKey.toLowerCase()] : values[String(keys.id)];
}
`, Errors: []rule_tester.InvalidTestCaseError{
			{Line: 6, Column: 46, EndLine: 6, EndColumn: 55, MessageId: "unnecessaryType"},
		}},
		{Code: `
declare const values: { 3: string; id: string; [key: string]: string };
const names = ['id'] as const;
const keys = ['other', ...names, ...names] as const;
function getValue(byName: boolean): string | undefined {
  return byName ? values[keys[2]] : values[keys.length];
}
`, Errors: []rule_tester.InvalidTestCaseError{
			{Line: 5, Column: 46, EndLine: 5, EndColumn: 55, MessageId: "unnecessaryType"},
		}},
		{Code: `
declare const values: { id: string; [key: string]: string };
const keys = Object.seal({ ['__proto__']: 'other', value: 'id' });
function getValue(): string | undefined {
  return values[keys.value];
}
`, Errors: []rule_tester.InvalidTestCaseError{
			{Line: 4, Column: 31, EndLine: 4, EndColumn: 40, MessageId: "unnecessaryType"},
		}},
		{Code: `
declare const values: { id: string; [key: string]: string };
const key = ' id'.trimStart().concat('-key');
function getValue(): string | undefined {
  return values[key.slice(0, -4)];
}
`, Errors: []rule_tester.InvalidTestCaseError{
			{Line: 4, Column: 31, EndLine: 4, EndColumn: 40, MessageId: "unnecessaryType"},
		}},
		{Code: `
declare const values: { null: string; [key: string]: string };
function getValue(): string | undefined {
  return values[String(null)];
}
`, Errors: []rule_tester.InvalidTestCaseError{
			{Line: 3, Column: 31, EndLine: 3, EndColumn: 40, MessageId: "unnecessaryType"},
		}},
		{Code: `
declare const values: { id: string; [key: string]: string };
function getValue(): string | undefined {
  return values['🔑id'.slice(2)];
}
`, Errors: []rule_tester.InvalidTestCaseError{
			{Line: 3, Column: 31, EndLine: 3, EndColumn: 40, MessageId: "unnecessaryType"},
		}},
		{Code: values + `const method = 'freeze';
const keys = Object[method](...[{ __proto__: null, value: 'other' }] as const);
const copy = { ...keys, value: 'id' };
function getValue(): string | undefined {
  return values[true ? copy.value : keys.value];
}
`, Errors: []rule_tester.InvalidTestCaseError{
			{Line: 5, Column: 31, EndLine: 5, EndColumn: 40, MessageId: "unnecessaryType"},
		}},
		{Code: values + `function getValue(): string | undefined {
  return values[['i', null, ...['d']].join('')];
}
`, Errors: []rule_tester.InvalidTestCaseError{
			{Line: 2, Column: 31, EndLine: 2, EndColumn: 40, MessageId: "unnecessaryType"},
		}},
		{Code: values + `const keys = ['id', 'other'];
function getValue(): string | undefined {
  return values[keys.at(-2.5)!];
}
`, Errors: []rule_tester.InvalidTestCaseError{
			{Line: 3, Column: 31, EndLine: 3, EndColumn: 40, MessageId: "unnecessaryType"},
		}},
		{Code: values + `function read(): string | undefined {
  return values['idxx'.substring(2, -1)];
}`, Errors: []rule_tester.InvalidTestCaseError{
			{Line: 2, Column: 27, EndLine: 2, EndColumn: 36, MessageId: "unnecessaryType"},
		}},
		{Code: values + `function getValue(): string | undefined {
  const key = { value: 'id' };
  const alias = key;
  Object.assign({}, key).value = 'missing';
  return values[alias.value];
}
function afterReassignment(): string | undefined {
  const key = { value: 'id' };
  let alias = key;
  alias = { value: 'other' };
  alias.value = 'missing';
  return values[key.value];
}
`, Errors: []rule_tester.InvalidTestCaseError{
			{Line: 2, Column: 31, EndLine: 2, EndColumn: 40, MessageId: "unnecessaryType"},
			{Line: 8, Column: 40, EndLine: 8, EndColumn: 49, MessageId: "unnecessaryType"},
		}},
	}
	for _, code := range []string{
		"Object.prototype.hasOwnProperty.call(keys, 'value');",
		"function peek(k: typeof keys) { return k.value; } peek.call(null, keys); peek.apply(null, [keys]);",
		"function drop(...items: (typeof keys)[]) { items.shift(); } drop(keys);",
		"const { ...copy } = keys; copy.value = 'missing';",
		"function pass(k: typeof keys) { return k; } pass(keys); pass({ value: 'id' }).value = 'missing';",
		"const [first] = [{ value: 'id' }, keys]; first.value = 'missing';",
		"const box = { keys, other: { value: 'id' } }; box.other.value = 'missing';",
		"[keys, { value: 'id' }].at(1)!.value = 'missing';",
		"[keys, { value: 'id' }].map(k => k)[1].value = 'missing';",
		"[keys].forEach(k => { k = { ...k }; k.value = 'missing'; });",
	} {
		invalid = append(invalid, rule_tester.InvalidTestCase{Code: lookup + code, Errors: []rule_tester.InvalidTestCaseError{
			{Line: 3, Column: 31, EndLine: 3, EndColumn: 40, MessageId: "unnecessaryType"},
		}})
	}
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.minimal.json", t, &NoMisleadingReturnTypeRule, valid, invalid)
}
