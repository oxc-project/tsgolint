package no_misleading_return_type

import (
	"strings"
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestNoMisleadingReturnTypeRule(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.minimal.json", t, &NoMisleadingReturnTypeRule, []rule_tester.ValidTestCase{
		{Code: `
function getValue() {
  return 'value';
}
    `},
		{Code: `
function getValue(): string {
  return 'value';
}
    `},
		{Code: `
function getValue(flag: boolean): string | null {
  if (flag) {
    return null;
  }
  return 'value';
}
    `},
		{Code: `
function getValue<T extends string | null>(value: T): string | null {
  return value;
}
    `},
		{Code: `
function getValues<T extends string | null>(value: T): (string | null)[] {
  const values = [value];
  return values;
}
    `},
		{Code: `
function getValue<T>(
  flag: boolean,
): (T extends unknown ? undefined : never) | string {
  if (flag) {
    return 'value';
  }
  return;
}
    `},
		{Code: `
function getValue(flag: boolean): ` + "`" + `value-${string}` + "`" + ` | 'fallback' {
  return flag ? 'value-ready' : 'fallback';
}
    `},
		{Code: `
function getValue<T extends { key?: string }>(value: T): T | Required<T> {
  return value;
}
    `},
		{Code: `
function createValue(): { left: string } | { right: number } {
  return { left: 'value', right: 1 };
}
    `},
		{Code: `
function createValue(): { key: string } | { key: number; size: number } {
  return { key: 'value', size: 1 };
}
    `},
		{Code: `
function createValues(): ({ key: string } | { key: number; size: number })[] {
  return [{ key: 'value', size: 1 }];
}
    `},
		{Code: `
function createValue(): { key: string } | Record<string, number> {
  return { key: 'value', size: 1 };
}
    `},
		{Code: `
type Sized = { key: number; size: number } | { other: string };
function createValue(): { key: string } | Sized {
  return { key: 'value', size: 1 };
}
    `},
		{Code: `
function getOptions(flag: boolean): { sizes: Record<string, number>[] } | null {
  if (flag) {
    return null;
  }
  return { sizes: [{ small: 1 }, { large: 2 }] };
}
    `},
		{Code: `
declare const value: string;
function getValue(): string | 'value' {
  return value;
}
    `},
		{Code: `
function getValue(flag: boolean): 'ready' | 'idle' | string | null {
  return flag ? 'ready' : null;
}
    `},
		{Code: `
function getValue(): 'ready' | string | null {
  return null;
}
    `},
		{Code: `
function getValue(flag: boolean): true | boolean | null {
  return flag ? false : null;
}
    `},
		{Code: `
type BooleanResult = boolean | 'fallback';
function getValue(flag: boolean): true | BooleanResult | null {
  return flag ? false : null;
}
    `},
		{Code: `
declare const result: string | null;
function getValue(): string | null {
  return result;
}
    `},
		{Code: `
declare const values: string[];
function getValue(): string | null {
  const value = values[0];
  return value ?? null;
}
      `, TSConfig: "tsconfig.noUncheckedIndexedAccess.json"},
		{Code: `
declare const values: string[];
function getValue(): string | undefined {
  return values[0];
}
    `},
		{Code: `
declare const values: Record<string, string>;
function getValue(key: string): string | undefined {
  return values[key];
}
    `},
		{Code: `
declare const values: Record<string, string>;
function getValue(): string | undefined {
  return values.key;
}
    `},
		{Code: `
declare const values: Record<string, string>;
function getValue(): string | undefined {
  return values['some-key'];
}
    `},
		{Code: `
interface Values {
  [key: string]: string;
  id: string;
}
declare const values: Values;
function getValue(key: string): string | undefined {
  return values[key];
}
    `},
		{Code: `
declare const value: string;
function getCharacter(): string | undefined {
  return value[0];
}
    `},
		{Code: `
declare const values: [string, string];
function getValue(index: number): string | undefined {
  return values[index];
}
    `},
		{Code: `
declare const values: [string, ...string[]];
function getValue(): string | undefined {
  return values[1];
}
    `},
		{Code: `
function getFirst<T>(values: T[]): T | undefined {
  return values[0];
}
    `},
		{Code: `
declare const values: string[];
const getValue = (): string | undefined => values[0];
    `},
		{Code: `
declare const values: string[];
async function getValue(): Promise<string | undefined> {
  return values[0];
}
    `},
		{Code: `
declare const values: Promise<string>[];
async function getValue(): Promise<string | undefined> {
  return await values[0];
}
    `},
		{Code: `
declare const values: string[];
function getValue(flag: boolean): string | undefined {
  return flag ? values[0] : values[1];
}
    `},
		{Code: `
declare const values: string[];
function getValue(): string | null {
  return values[0] ?? null;
}
    `},
		{Code: `
declare const values: string[];
function getValue(): string | null {
  return values[0] ?? values[1] ?? null;
}
    `},
		{Code: `
declare const values: string[];
declare const fallback: number;
function getValue(): string | number | null {
  return values[0] ?? fallback ?? null;
}
    `},
		{Code: `
declare const handlers: Record<string, () => string>;
function getHandler(name: string): (() => string) | null {
  return handlers[name] || null;
}
    `},
		{Code: `
declare const values: string[];
function getLength(): number | undefined {
  return values[0]?.length;
}
    `},
		{Code: `
declare const handlers: Record<string, () => string>;
function getValue(name: string): string | undefined {
  return handlers[name]?.();
}
    `},
		{Code: `
declare const values: { name: string }[];
function getLength(): number | undefined {
  return values[0]?.name.length;
}
    `},
		{Code: `
declare const handlers: Record<string, () => string>;
function getLength(name: string): number | undefined {
  return handlers[name]?.().length;
}
    `},
		{Code: `
declare const values: string[];
function getLength(): number | undefined {
  return (values[0] ?? values[1])?.length;
}
    `},
		{Code: `
declare const values: { name: string }[];
function getName(): string | undefined {
  return values[0] && values[0].name;
}
    `},
		{Code: `
declare const value: { name: string } | undefined;
function getName(): string | undefined {
  return value?.name;
}
    `},
		{Code: `
type Result = string | null;
function getValue(): Result {
  return 'value';
}
    `},
		{Code: `
declare const values: Array<string | null>;
function getValues(): Array<string | null> {
  return values;
}
    `},
		{Code: `
class Values extends Array<string | null> {
  [index: number]: string;
  override pop() {
    return null;
  }
}
function getValues(): (string | null)[] {
  return new Values();
}
    `},
		{Code: `
declare const result: Pick<Promise<string>, 'then'> &
  Omit<Promise<string | null>, 'then'>;
function getValue(): Promise<string | null> {
  return result;
}
    `},
		{Code: `
interface Result
  extends PromiseLike<string>, Omit<Promise<string | null>, 'then'> {
  then: Promise<string>['then'];
}
declare const result: Result;
function getValue(): Promise<string | null> {
  return result;
}
    `},
		{Code: `
class Values<T> extends Array<T | null> {
  [index: number]: T;
  override pop() {
    return null;
  }
}
function getValues(): Array<string | null> {
  return new Values<string>();
}
    `},
		{Code: `
declare const values: ArrayLike<string | null>;
function getValues(): ArrayLike<string | null> {
  return values;
}
    `},
		{Code: `
interface Values<T> {
  readonly [index: number]: T;
  current: T;
}
declare const values: { [index: number]: string; current: null };
function getValues(): Values<string | null> {
  return values;
}
    `},
		{Code: `
interface Result<T> extends PromiseLike<T> {
  current: T;
}
declare const result: Promise<string> & { current: null };
function getValue(): Result<string | null> {
  return result;
}
    `},
		{Code: `
function getValue(): string;
function getValue(): string | null {
  return 'value';
}
    `},
		{Code: `
const getValue: () => string | null = (): string | null => 'value';
    `},
		{Code: `
class Provider {
  getValue: () => string | null = (): string | null => 'value';
}
    `},
		{Code: `
interface Provider {
  getValue(): string | null;
}
class ProviderImpl implements Provider {
  accessor getValue = (): string | null => 'value';
}
      `},
		{Code: `
interface Provider {
  getValue(): string | null;
}
const provider = {
  getValue(): string | null {
    return 'value';
  },
} as Provider;
    `},
		{Code: `
interface Provider {
  getValue(): string | null;
}
const provider = {
  getValue(): string | null {
    return 'value';
  },
} satisfies Provider;
      `},
		{Code: `
interface Provider {
  getValue(): string | null;
}
class ProviderImpl implements Provider {
  getValue(): string | null {
    return 'value';
  }
}
    `},
		{Code: `
interface NumericProvider {
  [key: number]: () => string | null;
}
interface NamedProvider {
  [key: string]: () => string | null;
}
class ProviderImpl implements NumericProvider, NamedProvider {
  [key: string]: () => string | null;
  getValue(): string | null {
    return 'value';
  }
}
    `},
		{Code: `
interface Provider {
  [key: string]: () => string | null;
}
class ProviderImpl implements Provider {
  [key: string]: () => string | null;
  getValue(): string | null {
    return 'value';
  }
}
    `},
		{Code: `
interface Provider {
  [key: number]: () => string | null;
}
class ProviderImpl implements Provider {
  [key: number]: () => string | null;
  '0'(): string | null {
    return 'value';
  }
}
    `},
		{Code: `
interface Provider {
  [key: string]: () => string | null;
}
class ProviderImpl implements Provider {
  [key: string]: () => string | null;
  0(): string | null {
    return 'value';
  }
}
    `},
		{Code: `
interface Provider {
  [key: ` + "`" + `get${string}` + "`" + `]: () => string | null;
}
class ProviderImpl implements Provider {
  [key: ` + "`" + `get${string}` + "`" + `]: () => string | null;
  getValue(): string | null {
    return 'value';
  }
}
    `},
		{Code: `
interface Provider {
  [key: ` + "`" + `get${string}` + "`" + `]: () => string | null;
}
class ProviderImpl implements Provider {
  [key: ` + "`" + `get${string}` + "`" + `]: () => string | null;
  other(): string | null {
    return 'value';
  }
}
    `},
		{Code: `
interface Provider {
  [key: symbol]: () => string | null;
}
declare const method: unique symbol;
class ProviderImpl implements Provider {
  [key: symbol]: () => string | null;
  [method](): string | null {
    return 'value';
  }
}
    `},
		{Code: `
interface Provider {
  getValue: () => string | null;
}
class ProviderImpl implements Provider {
  getValue = (): string | null => 'value';
}
    `},
		{Code: `
class Base {
  getValue = (): string | null => (Math.random() > 0.5 ? 'value' : null);
}
class Derived extends Base {
  override getValue = (): string | null => 'value';
}
    `},
		{Code: `
function getValue(): string | null {
  throw new Error('unreachable');
}
    `},
		{Code: `
function getValue(): string | null {
  return JSON.parse('"value"');
}
    `},
		{Code: `
function getValue(flag: boolean): string | undefined {
  if (flag) {
    return 'value';
  }
}
    `},
		{Code: `
class Values {
  getValue(): string;
  getValue(): string | null {
    return 'value';
  }
}
    `},
		{Code: `
class Base {
  static getValue(): string | null {
    return Math.random() > 0.5 ? 'value' : null;
  }
}
class Derived extends Base {
  static getValue(): string | null {
    return 'value';
  }
}
    `},
		{Code: `
declare const scope: object;
with (scope) {
  class Base {
    getValue(): string | null {
      return Math.random() > 0.5 ? 'value' : null;
    }
  }
  class Derived extends Base {
    getValue(): string | null {
      return 'value';
    }
  }
}
    `},
		{Code: `
declare const method: unique symbol;
class Base {
  [method](): string | null {
    return Math.random() > 0.5 ? 'value' : null;
  }
}
class Derived extends Base {
  [method](): string | null {
    return 'value';
  }
}
    `},
		{Code: `
class Base {
  getLabel(): string | null {
    return 'default';
  }
}
class Derived extends Base {
  override getLabel(): string | null {
    return null;
  }
}
    `},
		{Code: `
class Base {
  getLabel(): string | null {
    return 'default';
  }
}
const Derived = class extends Base {};
    `},
		{Code: `
class Base {
  getLabel(): string | null {
    return 'default';
  }
}
class Implementation implements Base {
  getLabel(): string | null {
    return null;
  }
}
    `},
		{Code: `
class Base {
  getLabel(): string | null {
    return 'default';
  }
}
interface Labeled extends Base {
  getLabel(): string | null;
}
    `},
		{Code: `
abstract class Base {
  getLabel(): string | null {
    return 'default';
  }
}
    `},
		{Code: `
function preserveClass<T extends Function>(value: T): T {
  return value;
}

@preserveClass
class Values {
  getValue(): string | null {
    return 'value';
  }
}
    `},
		{Code: `
function replaceMethod(
  _target: object,
  _propertyKey: string | symbol,
  descriptor: TypedPropertyDescriptor<() => string | null>,
): void {
  descriptor.value = () => null;
}

class Values {
  @replaceMethod
  getValue(): string | null {
    return 'value';
  }
}
    `},
		{Code: `
class Field {
  #value: string | null = null;

  get value(): string | null {
    return this.#value ?? '';
  }
  set value(value) {
    this.#value = value;
  }
}
    `},
		{Code: `
const key = 'value';
class Field {
  #value: string | null = null;

  get [key](): string | null {
    return this.#value ?? '';
  }
  set [key](value) {
    this.#value = value;
  }
}
    `},
		{Code: `
let current: string | null = null;
const field = {
  get value(): string | null {
    return current ?? '';
  },
  set value(value) {
    current = value;
  },
};
    `},
		{Code: `
async function getValue(flag: boolean): Promise<string | null> {
  if (flag) {
    return 'value';
  }
  return null;
}
    `},
		{Code: `
type Swapped<Value, Key> = Map<Key, Value>;
declare const values: Map<string, string | null>;
function getValues(): Swapped<string | null, string | number> {
  return values;
}
    `},
		{Code: `
function createProvider() {
  type Promise<T> = { value: T };
  function getValue(): Promise<string | null> {
    return { value: 'value' };
  }
  return getValue;
}
    `},
		{Code: `
function createValues() {
  interface ArrayLike<T> {
    readonly length: T;
  }
  function getValues(): ArrayLike<number | string> {
    return ['value'];
  }
  return getValues;
}
    `},
		{Code: `
function createProvider() {
  type Promise<T> = globalThis.Promise<T>;
  async function getValue(): Promise<string | null> {
    return 'value';
  }
  return getValue;
}
    `},
		{Code: `
interface Results {
  value: Promise<string | null>;
}
async function getValue(): Results['value'] {
  return 'value';
}
    `},
		// Type-invalid code must not be reported.
		{Code: `
interface InvalidThenable {
  then(onfulfilled: string): unknown;
}
declare const thenable: InvalidThenable;
async function getValue(): Promise<string | null> {
  return thenable;
}
    `},
		{Code: `
declare const values: Generator<string, void>;
function* getValues(): Generator<string | null, Generator<string, void>> {
  yield null;
  return values;
}
    `},
		{Code: `
declare const value: unknown;
function getValue(): unknown | string {
  return value;
}
    `},
		{Code: `
function getValue(): string | never {
  return 'value';
}
    `},
		{Code: `
function getValue(): string | any {
  return 1;
}
    `},
		{Code: `
async function getValue(): Promise<string | unknown> {
  return 1;
}
    `},
		{Code: `
declare function fail(): never;
function getValue(): string | null {
  return fail();
}
    `},
		{Code: `
function getValue(flag: boolean): string | void {
  if (flag) {
    return 'value';
  }
  return;
}
    `},
		{Code: `
function getValue(flag: boolean): string | undefined {
  if (flag) {
    return;
  }
  return 'value';
}
    `},
		{Code: `
type TextValue = string;
function getValue(): string | TextValue {
  return 'value';
}
    `},
		{Code: `
function getValues(): (string | null)[] | Array<string | null> {
  return ['value'];
}
    `},
		{Code: `
function isTextValue(value: unknown): value is string | number {
  return typeof value === 'string';
}
    `},
		{Code: `
function getValues(): (string | null)[] {
  return [];
}
    `},
		{Code: `
function getResult(flag: boolean): [string | null, Error | null] {
  return flag ? ['value', null] : [null, new Error('message')];
}
    `},
		{Code: `
function getValues(): [first: string, second?: string | undefined] {
  return ['first', 'second'];
}
    `},
		{Code: `
function getValues(): [string, (string | null)?] {
  return ['first', 'second'];
}
    `},
		{Code: `
function getValues(): [string | null, ...number[]] {
  return ['value', 1, 2];
}
    `},
		{Code: `
function createValue(flag: boolean): { readonly name: string | null } {
  return flag ? { name: 'value' } : { name: null };
}
    `},
		{Code: `
function createValue(): { a: string | number } {
  return { a: 'no numbers here' };
}
    `},
		{Code: `
declare const key: unique symbol;
function createValue(): {
  readonly [key]: string | null;
  getName(): string | null;
  readonly name?: string | null;
} {
  return { [key]: 'value', getName: () => 'value', name: 'value' };
}
    `},
		{Code: `
function getKey(): keyof { readonly length: number | string } {
  return 'length';
}
    `},
		{Code: `
function getGetter(): () => string | null {
  return () => 'value';
}
    `},
		{Code: `
function getValues(): Set<string | null> {
  return new Set();
}
    `},
		{Code: `
interface Sink<T> {
  write(value: T): void;
}
declare const sink: Sink<string>;
function getSink(): Sink<string | null> {
  return sink;
}
    `},
		{Code: `
interface Sink<T> {
  write: (value: T) => void;
}
declare const sink: Sink<Record<string, unknown> | string>;
function getSink(): Sink<{ id: number } | string> {
  return sink;
}
    `},
		{Code: `
interface Box<T> {
  value: T;
}
function createBox(): Box<string | null> {
  return { value: 'value' };
}
    `},
		{Code: `
type Maybe<T> = T | null;
function getValue(): Maybe<string | undefined> {
  return 'value';
}
    `},
		{Code: `
interface Thenable {
  then: PromiseLike<string>['then'];
}
declare const thenable: Thenable;
function getValue(): PromiseLike<string | null> {
  return thenable;
}
    `},
		{Code: `
type Async<T> = Promise<T>;
async function getValue(): Async<string | null> {
  return 'value';
}
    `},
		{Code: `
declare function run(callback: () => void): void;
function getStatus(): 'idle' | 'loading' {
  let status: 'idle' | 'loading' = 'idle';
  run(() => {
    status = 'loading';
  });
  return status;
}
    `},
		{Code: `
declare function run(callback: () => void): void;
function getStatus(): 'idle' | 'loading' {
  let status: 'idle' | 'loading' = 'idle';
  run(() => {
    status = 'loading';
  });
  const current = status;
  return current;
}
    `},
		{Code: `
declare function tick(): Promise<void>;
let phase: 'idle' | 'busy' = 'idle';
async function work(): Promise<'idle' | 'busy'> {
  phase = 'busy';
  await tick();
  phase = 'idle';
  await tick();
  return phase;
}
    `},
		// Without strictNullChecks, every type already includes null and undefined.
		{Code: `
function getValue(): string | null | undefined {
  return 'value';
}
      `, TSConfig: "tsconfig.unstrict.json"},
		// A property without a type annotation is an error under noImplicitAny.
		{Code: `
function createValue(flag: boolean): { readonly untyped } | string {
  return flag ? { untyped: 1 } : 'value';
}
      `, TSConfig: "tsconfig.unstrict.json"},
	}, []rule_tester.InvalidTestCase{
		{Code: `
class Provider {
  accessor getValue = (): string | null => 'value';
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 36, EndColumn: 40, EndLine: 3, Line: 3, MessageId: "unnecessaryType"}}},
		{Code: `
class Provider {
  getValue = (): string | null => 'value';
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 27, EndColumn: 31, EndLine: 3, Line: 3, MessageId: "unnecessaryType"}}},
		{Code: `
function getValue(): string | null {
  return 'value';
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 31, EndColumn: 35, EndLine: 2, Line: 2, MessageId: "unnecessaryType"}}},
		{Code: `
function getValue(): string | (number | null) {
  return 1;
}
      `, Errors: []rule_tester.InvalidTestCaseError{
			{Column: 22, EndColumn: 28, EndLine: 2, Line: 2, MessageId: "unnecessaryType"},
			{Column: 41, EndColumn: 45, EndLine: 2, Line: 2, MessageId: "unnecessaryType"},
		}},
		{Code: `
class Values {
  static getValue(): string | null {
    return 'value';
  }
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 31, EndColumn: 35, EndLine: 3, Line: 3, MessageId: "unnecessaryType"}}},
		{Code: `
class Values {
  getValue(): string | null {
    return 'value';
  }
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 24, EndColumn: 28, EndLine: 3, Line: 3, MessageId: "unnecessaryType"}}},
		{Code: `
class Base {
  #getValue(): string | null {
    return Math.random() > 0.5 ? 'value' : null;
  }
}
class Derived extends Base {
  #getValue(): string | null {
    return 'value';
  }
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 25, EndColumn: 29, EndLine: 8, Line: 8, MessageId: "unnecessaryType"}}},
		{Code: `
interface Provider {
  getValue(): string | null;
}
class ProviderImpl implements Provider {
  static getValue(): string | null {
    return 'value';
  }

  getValue(): string | null {
    return Math.random() > 0.5 ? 'value' : null;
  }
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 31, EndColumn: 35, EndLine: 6, Line: 6, MessageId: "unnecessaryType"}}},
		{Code: `
class Base {
  static [key: string]: () => number;
}
class Derived extends Base {
  static getValue(): string | null {
    return 'value';
  }
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 31, EndColumn: 35, EndLine: 6, Line: 6, MessageId: "unnecessaryType"}}},
		{Code: `
class Base {
  private getLabel(): string | null {
    return 'default';
  }
}
class Derived extends Base {}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 32, EndColumn: 36, EndLine: 3, Line: 3, MessageId: "unnecessaryType"}}},
		{Code: `
class Base {
  #getLabel(): string | null {
    return 'default';
  }
}
class Derived extends Base {}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 25, EndColumn: 29, EndLine: 3, Line: 3, MessageId: "unnecessaryType"}}},
		{Code: `
class Values {
  getValue(): string | null {
    return 'value';
  }
}
new Values();
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 24, EndColumn: 28, EndLine: 3, Line: 3, MessageId: "unnecessaryType"}}},
		{Code: `
interface Provider {
  [key: number]: () => string | null;
}
class ProviderImpl implements Provider {
  [key: number]: () => string | null;
  getValue(): string | null {
    return 'value';
  }
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 24, EndColumn: 28, EndLine: 7, Line: 7, MessageId: "unnecessaryType"}}},
		{Code: `
interface Provider {
  [key: symbol]: () => string | null;
}
class ProviderImpl implements Provider {
  [key: symbol]: () => string | null;
  0(): string | null {
    return 'value';
  }
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 17, EndColumn: 21, EndLine: 7, Line: 7, MessageId: "unnecessaryType"}}},
		{Code: `
interface Provider {
  [key: string]: () => string | null;
}
declare const method: unique symbol;
class ProviderImpl implements Provider {
  [key: string]: () => string | null;
  [method](): string | null {
    return 'value';
  }
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 24, EndColumn: 28, EndLine: 8, Line: 8, MessageId: "unnecessaryType"}}},
		{Code: `
interface Provider {
  [key: string]: () => string | null;
}
class ProviderImpl implements Provider {
  [key: string]: () => string | null;
  #getValue(): string | null {
    return 'value';
  }
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 25, EndColumn: 29, EndLine: 7, Line: 7, MessageId: "unnecessaryType"}}},
		{Code: "const getValue = (): string | null => 'value';", Errors: []rule_tester.InvalidTestCaseError{{Column: 31, EndColumn: 35, EndLine: 1, Line: 1, MessageId: "unnecessaryType"}}},
		{Code: `
const getValue = function (): string | null {
  return 'value';
};
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 40, EndColumn: 44, EndLine: 2, Line: 2, MessageId: "unnecessaryType"}}},
		{Code: `
async function getValue(): Promise<string | null> {
  return 'value';
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 45, EndColumn: 49, EndLine: 2, Line: 2, MessageId: "unnecessaryType"}}},
		{Code: `
async function getValue(): globalThis.Promise<string | null> {
  return 'value';
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 56, EndColumn: 60, EndLine: 2, Line: 2, MessageId: "unnecessaryType"}}},
		{Code: `
declare const result: Pick<Promise<string>, 'then'> &
  Omit<Promise<string | null>, 'then'>;
async function getValue(): Promise<string | null> {
  return result;
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 45, EndColumn: 49, EndLine: 4, Line: 4, MessageId: "unnecessaryType"}}},
		{Code: `
async function getValue<T>(value: T): Promise<T | null> {
  return value;
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 51, EndColumn: 55, EndLine: 2, Line: 2, MessageId: "unnecessaryType"}}},
		{Code: `
function getValue<T>(value: T): Promise<T | null> {
  return Promise.resolve(value);
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 45, EndColumn: 49, EndLine: 2, Line: 2, MessageId: "unnecessaryType"}}},
		{Code: `
function getValue(): PromiseLike<string | null> {
  return Promise.resolve('value');
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 43, EndColumn: 47, EndLine: 2, Line: 2, MessageId: "unnecessaryType"}}},
		{Code: `
async function getValue(): Promise<Promise<string> | null> {
  return 'value';
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 54, EndColumn: 58, EndLine: 2, Line: 2, MessageId: "unnecessaryType"}}},
		{Code: `
function getValues(): Array<string | null> {
  return ['value'];
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 38, EndColumn: 42, EndLine: 2, Line: 2, MessageId: "unnecessaryType"}}},
		{Code: `
function getValues(): (string | null)[] {
  return ['value'];
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 33, EndColumn: 37, EndLine: 2, Line: 2, MessageId: "unnecessaryType"}}},
		{Code: `
function getValues(): readonly (string | null)[] {
  return ['value'];
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 42, EndColumn: 46, EndLine: 2, Line: 2, MessageId: "unnecessaryType"}}},
		{Code: `
function getValues<T extends string[]>(values: T): Array<string | null> {
  return values;
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 67, EndColumn: 71, EndLine: 2, Line: 2, MessageId: "unnecessaryType"}}},
		{Code: `
declare const values: string[] | number[];
function getValues(): Array<string | number | null> {
  return values;
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 47, EndColumn: 51, EndLine: 3, Line: 3, MessageId: "unnecessaryType"}}},
		{Code: `
declare const values: { name: string } & string[];
function getValues(): Array<string | null> {
  return values;
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 38, EndColumn: 42, EndLine: 3, Line: 3, MessageId: "unnecessaryType"}}},
		{Code: `
declare const values: readonly [string, number];
function getValues(): readonly (string | number | null)[] {
  return values;
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 51, EndColumn: 55, EndLine: 3, Line: 3, MessageId: "unnecessaryType"}}},
		{Code: `
interface Values extends ReadonlyArray<string> {}
declare const values: Values;
function getValues(): ReadonlyArray<string | null> {
  return values;
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 46, EndColumn: 50, EndLine: 4, Line: 4, MessageId: "unnecessaryType"}}},
		{Code: `
declare const values: ArrayLike<string>;
function getValues(): ArrayLike<string | null> {
  return values;
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 42, EndColumn: 46, EndLine: 3, Line: 3, MessageId: "unnecessaryType"}}},
		{Code: `
function getValue(): Promise<string | null> {
  return Promise.resolve('value');
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 39, EndColumn: 43, EndLine: 2, Line: 2, MessageId: "unnecessaryType"}}},
		{Code: `
function getValue(): 'ready' | 'idle' {
  return 'ready';
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 32, EndColumn: 38, EndLine: 2, Line: 2, MessageId: "unnecessaryType"}}},
		{Code: `
function getValue(): true | boolean | number {
  return 1;
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 29, EndColumn: 36, EndLine: 2, Line: 2, MessageId: "unnecessaryType"}}},
		{Code: `
function createValue(): { kind: 'ready' } | { kind: 'idle' } {
  return { kind: 'ready' };
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 45, EndColumn: 61, EndLine: 2, Line: 2, MessageId: "unnecessaryType"}}},
		{Code: `
function createValue(): { left: string } | { right: number } | null {
  return { left: 'value', right: 1 };
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 64, EndColumn: 68, EndLine: 2, Line: 2, MessageId: "unnecessaryType"}}},
		{Code: `
function createPoint(): { x: number } | { y: number } | { z: number } {
  return { x: 1, y: 2 };
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 57, EndColumn: 70, EndLine: 2, Line: 2, MessageId: "unnecessaryType"}}},
		{Code: `
function createValue(): { key: string } | { key: string; size: number } | null {
  return { key: 'value', size: 1 };
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 75, EndColumn: 79, EndLine: 2, Line: 2, MessageId: "unnecessaryType"}}},
		{Code: `
function createValues():
  { key: string }[] | { key: string; size: number }[] | null {
  return [{ key: 'value', size: 1 }];
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 57, EndColumn: 61, EndLine: 3, Line: 3, MessageId: "unnecessaryType"}}},
		{Code: `
declare const value: { kind: 'ready' | 'idle' };
function getValue(): { kind: 'ready' } | { kind: 'idle' } | null {
  return value;
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 61, EndColumn: 65, EndLine: 3, Line: 3, MessageId: "unnecessaryType"}}},
		{Code: `
declare const missing: unique symbol;
function getValue(): object | typeof missing {
  return {};
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 31, EndColumn: 45, EndLine: 3, Line: 3, MessageId: "unnecessaryType"}}},
		{Code: `
type TextValue = string;
type MissingValue = null;
function getValue(): TextValue | MissingValue {
  return 'value';
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 34, EndColumn: 46, EndLine: 4, Line: 4, MessageId: "unnecessaryType"}}},
		{Code: `
function getValue<T>(value: T): T | null {
  return value;
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 37, EndColumn: 41, EndLine: 2, Line: 2, MessageId: "unnecessaryType"}}},
		{Code: `
function getValue<T>(values: Map<string, T>, key: string): T | null {
  return values.get(key)!;
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 64, EndColumn: 68, EndLine: 2, Line: 2, MessageId: "unnecessaryType"}}},
		{Code: `
function getValue<T extends string | null>(value: T): string | null | number {
  return value;
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 71, EndColumn: 77, EndLine: 2, Line: 2, MessageId: "unnecessaryType"}}},
		{Code: `
function getValue(): ` + "`" + `value-${string}` + "`" + ` | 'fallback' {
  return 'fallback';
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 22, EndColumn: 39, EndLine: 2, Line: 2, MessageId: "unnecessaryType"}}},
		{Code: `
function getValue(): boolean | null {
  return true;
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 32, EndColumn: 36, EndLine: 2, Line: 2, MessageId: "unnecessaryType"}}},
		{Code: `
const values = {
  getValue(): string | null {
    return 'value';
  },
};
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 24, EndColumn: 28, EndLine: 3, Line: 3, MessageId: "unnecessaryType"}}},
		{Code: `
const values = {
  get current(): string | null {
    return 'value';
  },
};
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 27, EndColumn: 31, EndLine: 3, Line: 3, MessageId: "unnecessaryType"}}},
		{Code: `
class Field {
  #value = '';

  get value(): string | null {
    return this.#value;
  }
  set value(value: string | null) {
    this.#value = value ?? '';
  }
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 25, EndColumn: 29, EndLine: 5, Line: 5, MessageId: "unnecessaryType"}}},
		{Code: `
function getValue(): string | null {
  function getFallback(): null {
    return null;
  }
  getFallback;
  return 'value';
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 31, EndColumn: 35, EndLine: 2, Line: 2, MessageId: "unnecessaryType"}}},
		{Code: `
declare const result: string | number;
function getValue(): string | number | null {
  return result;
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 40, EndColumn: 44, EndLine: 3, Line: 3, MessageId: "unnecessaryType"}}},
		{Code: `
const values = ['value'] as const;
function getValue(): string | null {
  return values[0];
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 31, EndColumn: 35, EndLine: 3, Line: 3, MessageId: "unnecessaryType"}}},
		{Code: `
declare const values: string[];
function getValue(): string | null {
  return values[0];
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 31, EndColumn: 35, EndLine: 3, Line: 3, MessageId: "unnecessaryType"}}},
		{Code: `
function getValue(): string | null {
  const [value] = ['value'] as const;
  return value;
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 31, EndColumn: 35, EndLine: 2, Line: 2, MessageId: "unnecessaryType"}}},
		{Code: `
declare const values: string[];
function getValue(): string | null {
  return values[0] ?? 'fallback';
}
      `, TSConfig: "tsconfig.noUncheckedIndexedAccess.json", Errors: []rule_tester.InvalidTestCaseError{{Column: 31, EndColumn: 35, EndLine: 3, Line: 3, MessageId: "unnecessaryType"}}},
		{Code: `
declare const values: string[];
function getValue(): string | null | undefined {
  return values[0] ?? null;
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 38, EndColumn: 47, EndLine: 3, Line: 3, MessageId: "unnecessaryType"}}},
		{Code: `
declare const values: string[];
function getValue(): string | undefined {
  return values[0] ?? 'fallback';
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 31, EndColumn: 40, EndLine: 3, Line: 3, MessageId: "unnecessaryType"}}},
		{Code: `
declare const value: string;
function getValue(): string | null {
  return value ?? null;
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 31, EndColumn: 35, EndLine: 3, Line: 3, MessageId: "unnecessaryType"}}},
		{Code: `
declare const values: string[];
function getValue(): string | undefined {
  return values[0]!;
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 31, EndColumn: 40, EndLine: 3, Line: 3, MessageId: "unnecessaryType"}}},
		{Code: `
declare const values: string[];
function getValue(): string | undefined {
  return values[0] + values[1];
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 31, EndColumn: 40, EndLine: 3, Line: 3, MessageId: "unnecessaryType"}}},
		{Code: `
declare const values: { name: string }[];
function getName(): string | undefined {
  return values[0].name;
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 30, EndColumn: 39, EndLine: 3, Line: 3, MessageId: "unnecessaryType"}}},
		{Code: `
declare const data: { values: string[] };
function getLength(): number | undefined {
  return data?.values[0].length;
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 32, EndColumn: 41, EndLine: 3, Line: 3, MessageId: "unnecessaryType"}}},
		{Code: `
declare const values: [string, string];
function getValue(): string | undefined {
  return values[0];
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 31, EndColumn: 40, EndLine: 3, Line: 3, MessageId: "unnecessaryType"}}},
		{Code: `
interface Values {
  [key: string]: string;
  id: string;
}
declare const values: Values;
function getValue(): string | undefined {
  return values.id;
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 31, EndColumn: 40, EndLine: 7, Line: 7, MessageId: "unnecessaryType"}}},
		{Code: `
interface Values {
  [key: string]: string;
  id: string;
}
declare const values: Values;
const key = 'id';
function getValue(): string | undefined {
  return values[key];
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 31, EndColumn: 40, EndLine: 8, Line: 8, MessageId: "unnecessaryType"}}},
		{Code: `
declare const values: { first: string; second: string };
function getValue(key: 'first' | 'second'): string | undefined {
  return values[key];
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 54, EndColumn: 63, EndLine: 3, Line: 3, MessageId: "unnecessaryType"}}},
		{Code: `
declare const values: string[][];
function getValues(): (string | null)[] | undefined {
  return values[0];
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 33, EndColumn: 37, EndLine: 3, Line: 3, MessageId: "unnecessaryType"}}},
		{Code: `
function getValue<T, U>(value: T): T | (U extends string ? string : number) {
  return value;
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 41, EndColumn: 75, EndLine: 2, Line: 2, MessageId: "unnecessaryType"}}},
		{Code: `
enum AllowedType {
  Number,
  String,
  Unknown,
}
enum TypeFlags {
  Unknown = 2,
}
declare function getAllowedType(): AllowedType;
function getValue(): AllowedType | TypeFlags.Unknown | undefined {
  return getAllowedType();
}
      `, Errors: []rule_tester.InvalidTestCaseError{
			{Column: 36, EndColumn: 53, EndLine: 11, Line: 11, MessageId: "unnecessaryType"},
			{Column: 56, EndColumn: 65, EndLine: 11, Line: 11, MessageId: "unnecessaryType"},
		}},
		{Code: `
enum FirstText {
  Value = 'value',
}
enum SecondText {
  Value = 'value',
}
function getText(): FirstText.Value | SecondText.Value {
  return FirstText.Value;
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 39, EndColumn: 55, EndLine: 8, Line: 8, MessageId: "unnecessaryType"}}},
		{Code: `
function getValues(): Set<string | null> {
  return new Set(['value']);
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 36, EndColumn: 40, EndLine: 2, Line: 2, MessageId: "unnecessaryType"}}},
		{Code: `
declare const values: string[];
function getValues(): Array<string | undefined> {
  return values;
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 38, EndColumn: 47, EndLine: 3, Line: 3, MessageId: "unnecessaryType"}}},
		{Code: `
function getValue<T extends undefined>(): string | T {
  return 'value';
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 52, EndColumn: 53, EndLine: 2, Line: 2, MessageId: "unnecessaryType"}}},
		{Code: `
interface InvalidThenable {
  then(onfulfilled: string): unknown;
}
function getValue(): Promise<string | InvalidThenable> {
  return Promise.resolve('value');
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 39, EndColumn: 54, EndLine: 5, Line: 5, MessageId: "unnecessaryType"}}},
		{Code: `
function getValue(): string | undefined {
  return 'value';
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 31, EndColumn: 40, EndLine: 2, Line: 2, MessageId: "unnecessaryType"}}},
		{Code: `
function getValue(flag: boolean): string | undefined {
  if (flag) {
    return 'value';
  }
  throw new Error('message');
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 44, EndColumn: 53, EndLine: 2, Line: 2, MessageId: "unnecessaryType"}}},
		{Code: `
declare function fail(): never;
function getValue(flag: boolean): string | null {
  if (flag) {
    return fail();
  }
  return 'value';
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 44, EndColumn: 48, EndLine: 3, Line: 3, MessageId: "unnecessaryType"}}},
		{Code: `
function getValue(): string | void {
  return 'value';
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 31, EndColumn: 35, EndLine: 2, Line: 2, MessageId: "unnecessaryType"}}},
		{Code: `
async function getValue(): Promise<string | undefined> {
  return 'value';
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 45, EndColumn: 54, EndLine: 2, Line: 2, MessageId: "unnecessaryType"}}},
		{Code: `
type TextValue = string;
function getValue(): string | TextValue | number {
  return 1;
}
      `, Errors: []rule_tester.InvalidTestCaseError{
			{Column: 22, EndColumn: 28, EndLine: 3, Line: 3, MessageId: "unnecessaryType"},
			{Column: 31, EndColumn: 40, EndLine: 3, Line: 3, MessageId: "unnecessaryType"},
		}},
		{Code: `
interface Config {
  name: string;
}
function getKey(): keyof Config | null {
  return 'name';
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 35, EndColumn: 39, EndLine: 5, Line: 5, MessageId: "unnecessaryType"}}},
		{Code: `
function getValues(): Promise<Array<string | null>> {
  return Promise.resolve(['value']);
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 46, EndColumn: 50, EndLine: 2, Line: 2, MessageId: "unnecessaryType"}}},
		{Code: `
async function getValues(): Promise<Array<string | null>> {
  return ['value'];
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 52, EndColumn: 56, EndLine: 2, Line: 2, MessageId: "unnecessaryType"}}},
		{Code: `
function getValues(): ArrayLike<string | null> {
  return ['value'];
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 42, EndColumn: 46, EndLine: 2, Line: 2, MessageId: "unnecessaryType"}}},
		{Code: `
declare const values: string[];
function getValues(): ReadonlyArray<string | null> {
  return values;
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 46, EndColumn: 50, EndLine: 3, Line: 3, MessageId: "unnecessaryType"}}},
		{Code: `
function getValues(): [string | null, number] {
  return ['value', 1];
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 33, EndColumn: 37, EndLine: 2, Line: 2, MessageId: "unnecessaryType"}}},
		{Code: `
function getResult(): [value: string | null, error: Error | null] {
  return ['value', null];
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 40, EndColumn: 44, EndLine: 2, Line: 2, MessageId: "unnecessaryType"}}},
		{Code: `
declare const values: [string, number] & { extra: boolean };
function getValues(): readonly [string | null, number] {
  return values;
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 42, EndColumn: 46, EndLine: 3, Line: 3, MessageId: "unnecessaryType"}}},
		{Code: `
function createValue(): { readonly a: string | number } {
  return { a: 'no numbers here' };
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 48, EndColumn: 54, EndLine: 2, Line: 2, MessageId: "unnecessaryType"}}},
		{Code: `
function createValue(): {
  readonly 'quoted-name': { readonly name: string | null };
} {
  return { 'quoted-name': { name: 'value' } };
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 53, EndColumn: 57, EndLine: 3, Line: 3, MessageId: "unnecessaryType"}}},
		{Code: `
function createValue():
  { kind: 'ready'; readonly value: string | null } | { kind: 'idle' } {
  return { kind: 'ready', value: 'value' };
}
      `, Errors: []rule_tester.InvalidTestCaseError{
			{Column: 45, EndColumn: 49, EndLine: 3, Line: 3, MessageId: "unnecessaryType"},
			{Column: 54, EndColumn: 70, EndLine: 3, Line: 3, MessageId: "unnecessaryType"},
		}},
		{Code: `
function getValues(): Map<string | number, string | null> {
  return new Map([['key', 'value']]);
}
      `, Errors: []rule_tester.InvalidTestCaseError{
			{Column: 36, EndColumn: 42, EndLine: 2, Line: 2, MessageId: "unnecessaryType"},
			{Column: 53, EndColumn: 57, EndLine: 2, Line: 2, MessageId: "unnecessaryType"},
		}},
		{Code: `
class Box<T> {
  constructor(readonly value: T) {}
}
function createBox(): Box<string | null> {
  return new Box('value');
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 36, EndColumn: 40, EndLine: 5, Line: 5, MessageId: "unnecessaryType"}}},
		{Code: `
namespace Shapes {
  export class Box<T> {
    constructor(readonly value: T) {}
  }
}
import Box = Shapes.Box;
function createBox(): Box<string | null> {
  return new Box('value');
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 36, EndColumn: 40, EndLine: 8, Line: 8, MessageId: "unnecessaryType"}}},
		{Code: `
function createFactory<T>(first: T) {
  class Pair<U> {
    constructor(
      readonly first: T,
      readonly second: U,
    ) {}
  }
  function createPair(): Pair<string | null> {
    return new Pair(first, 'value');
  }
  return createPair;
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 40, EndColumn: 44, EndLine: 9, Line: 9, MessageId: "unnecessaryType"}}},
		{Code: `
function findLast(items: string[]): string | null | undefined {
  let result: string | null = null;
  items.forEach(item => {
    result = item;
  });
  return result;
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 53, EndColumn: 62, EndLine: 2, Line: 2, MessageId: "unnecessaryType"}}},
		{Code: `
function getLabel(): string | null {
  let count = 0;
  setTimeout(() => {
    count += 1;
  });
  return String(count);
}
      `, TSConfig: "tsconfig.lib-dom.json", Errors: []rule_tester.InvalidTestCaseError{{Column: 31, EndColumn: 35, EndLine: 2, Line: 2, MessageId: "unnecessaryType"}}},
		{Code: `
function getValue(): string | null {
  let value: string | null = null;
  value = 'value';
  return value;
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 31, EndColumn: 35, EndLine: 2, Line: 2, MessageId: "unnecessaryType"}}},
		{Code: `
const value: string | null = Math.random() > 0.5 ? 'value' : null;
function getValue(): string | null {
  if (value === null) {
    return 'fallback';
  }
  return value;
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 31, EndColumn: 35, EndLine: 3, Line: 3, MessageId: "unnecessaryType"}}},
		{Code: `
declare const CustomPromise: PromiseConstructor;
function install(): PromiseConstructor | null {
  Promise = CustomPromise;
  return Promise;
}
      `, Errors: []rule_tester.InvalidTestCaseError{{Column: 42, EndColumn: 46, EndLine: 3, Line: 3, MessageId: "unnecessaryType"}}},
	})
}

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
		{Code: `function getValue(): string | null {
  const state: { value: string | null } = { value: 'ready' };
  const ref = state;
  function clear() { ref.value = null; }
  state.value = 'ready';
  clear();
  return state.value;
}`},
		{Code: `function getValue(): string | number | null {
  const state: { value: string | null } = { value: null };
  function set() { state.value = 'ready'; }
  state.value = null;
  set();
  return state.value;
}`},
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
		{Code: `function getValue(): string | null {
  const state: { value: string | null } = { value: 'ready' };
  function clear() { state.value = null; }
  state.value = 'ready';
  clear();
  if (state.value === null) throw new Error();
  return state.value;
}`, Errors: []rule_tester.InvalidTestCaseError{
			{Line: 1, Column: 31, EndLine: 1, EndColumn: 35, MessageId: "unnecessaryType"},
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
		{Code: values + "const keys = { value: 'id', nested: { count: 0 } }; keys.nested.count = 1;\n" + getValue},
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
		{Code: values + `const a = { value: 'id' }, b = { value: 'id', n: 0 };
[1].slice(b.n);
Object.assign(b, { value: 'missing' });
function read(flag: boolean): string | undefined {
  return flag ? values[a.value] : values[b.value];
}`},
		{Code: values + `function viaAlias(): string | undefined {
  const key = { value: 'id' };
  const alias = key;
  alias.value = 'missing';
  return values[key.value];
}`},
		{Code: `function first(items: string[]): string | undefined {
  const item = items[0];
  return item;
}`},
	}
	for _, write := range []string{
		"values[keys.value] = 'ok';",
		"const other: Record<string, string> = {}; other[(keys.value)] = 'ok';",
		"const counts: Record<string, number> = {}; counts[keys.value]++;",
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
		"function peek(k: typeof keys) {} const set: typeof peek = k => { k.value = 'missing'; }; set(keys);",
		"const box = { ref: keys, get read() { this.ref.value = 'missing'; return 0; } }; const field = 'read'; void box[field];",
		"const box = new Proxy({ ref: keys }, { set() { return true; } }); box.ref = { value: 'id' }; box.ref.value = 'missing';",
		"const field = { get name() { return 'value'; }, set name(v: string) {} }; field.name = 'other'; Reflect.set(keys, field.name, 'missing');",
		"function set(move: boolean, ...xs: (typeof keys)[]) { if (move) xs.shift(); xs[0].value = 'missing'; } set(true, { value: 'id' }, keys);",
		"const source = {}; Object.assign(source, { value: 'missing' }); Object.assign(keys, { ...source });",
		"function set(k: typeof keys) { k.value = 'missing'; } set.call(null, keys);",
		"function set(k: typeof keys) { k.value = 'missing'; } set.apply(null, [keys]);",
		"const other = { value: 'missing' }; Object.assign(keys, other); Object.assign(other, keys);",
		"function first(k: typeof keys, next: typeof keys) { k.value = 'missing'; } let x = keys; first(x, x = { value: 'id' });",
		"const box = { ref: keys }; const a = [box.ref, box.ref = { value: 'id' }]; a[0].value = 'missing';",
		"const box = { ref: keys }; box.ref ||= { value: 'id' }; box.ref.value = 'missing';",
		"const a = [{ value: 'id' }]; a.fill(keys); a.pop()!.value = 'missing';",
		"const a = [{ value: 'id' }]; const patch = { 0: a[0] }; patch[0] = keys; Object.assign(a, patch); a[0].value = 'missing';",
		"[keys, { value: 'id' }].map(k => ({ k }))[0].k.value = 'missing';",
		"[keys, { value: 'id' }].map((k, i, a) => ({ k: (a[1] = keys, k) }))[1].k.value = 'missing';",
		"const box = { key: keys, get count() { this.key.value = 'missing'; return 1; } }; Object.assign(keys, box);",
		"function save(this: typeof keys) { return () => { this.value = 'missing'; }; } const run = save.call(keys); save.call({ value: 'id' }); run();",
		"const box = { ref: keys }; const { ref } = box; box.ref = { value: 'id' }; ref.value = 'missing';",
		"function select(useKey: boolean) { if (useKey) return keys; return { value: 'id' }; } select(true).value = 'missing';",
		"function set(k: typeof keys) { k.value = 'missing'; } let k = keys; const args: [typeof keys] = [k]; k = { value: 'id' }; set.apply(null, args);",
		"function set(k: typeof keys) { arguments[0] = keys; arguments[0].value = 'missing'; } set({ value: 'id' });",
		"function set(k: typeof keys) { k.value = 'missing'; } const args: [typeof keys] = [{ value: 'id' }]; [args[0]] = [...([keys] as const)]; set.apply(null, args);",
		"function set(k: typeof keys) { k.value = 'missing'; } const args: [typeof keys] = [{ value: 'id' }]; const alias = args; alias[0] = keys; set.apply(null, args);",
		"function copy(this: { slot: typeof keys }, k: typeof keys) { this.slot.value = k.value; } copy.call({ slot: keys }, { value: 'missing' });",
		"function set(this: { slot: typeof keys }, k: typeof keys) { this.slot = keys; this.slot.value = k.value; } const obj = { set, slot: { value: 'id' } }; obj.set({ value: 'missing' });",
		"function set(k: typeof keys) { k.value = 'missing'; } const run = set.bind(null, keys); run();",
		"function set(k: typeof keys) { k.value = 'missing'; } set.call.bind(set)(null, keys);",
		"function id(k: typeof keys) { return k; } const get = id.bind(null, keys); get().value = 'missing';",
		"function set(this: (typeof keys)[]) { this[0].value = 'missing'; } set.call([keys]);",
		"function run(fn: (k: typeof keys) => void) { fn(keys); } run(k => { k.value = 'missing'; });",
		"const obj: { set(k: typeof keys): void } = { set(k) { k.value = 'missing'; } }; obj.set(keys);",
		"let k = keys; const map = new Map([['key', k]]); k = { value: 'id' }; map.get('key')!.value = 'missing';",
		"[{ value: 'id' }, keys].splice(-1)[0].value = 'missing';",
		"const first = (xs: (typeof keys)[]) => xs.map(x => x)[0]; first([{ value: 'id' }]); first([keys]).value = 'missing';",
		"const map = new Map([['key', keys]]); map.get('key')!.value = 'missing';",
		"const map = new Map<number, typeof keys>(); map.set(1, keys); map.get(1)!.value = 'missing';",
		"new Set([keys]).forEach(k => { k.value = 'missing'; });",
		"const list = [{ value: 'id' }, keys]; const ref = list; ref.reverse(); list.at(0)!.value = 'missing';",
		"[keys].find(k => k.value === 'id')!.value = 'missing';",
		"[keys].filter(Boolean)[0].value = 'missing';",
		"[keys].map(k => ({ k }))[0].k.value = 'missing';",
		"function set(this: typeof keys) { this.value = 'missing'; } set.call(keys);",
		"function pass(k: typeof keys) { return k; } pass.apply(null, [keys]).value = 'missing';",
		"function set(...items: (typeof keys)[]) { items.shift(); items.at(0)!.value = 'missing'; } set({ value: 'id' }, keys);",
		"const box = { get key() { return keys; } }; box.key.value = 'missing';",
		"const box = { get item() { return keys; }, set item(k: typeof keys) { k.value = 'missing'; } }; const field = 'item'; box[field] = keys;",
		"class Box { set item(k: typeof keys) {} get item() { return keys; } } new Box().item.value = 'missing';",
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
		"function set(k: typeof keys, enabled: boolean) { if (enabled) k.value = 'missing'; } set(keys, true);",
		"function set(k: typeof keys, flag: boolean) { const enabled = !flag; flag = true; if (enabled) k.value = 'missing'; } set(keys, false);",
		"function set(k: typeof keys, flag: boolean) { if (flag !== (flag = false)) k.value = 'missing'; } set(keys, true);",
		"function set(k: typeof keys, flag: boolean, enabled = !flag) { if (enabled) k.value = 'missing'; } set(keys, true); set(keys, false);",
		"function set(k: typeof keys, n: number) { n++; if (n > 0) k.value = 'missing'; } set(keys, 0);",
		"function set(k: typeof keys, flag: boolean) { for (let i = 0; i < 2; i++) { if (flag) k.value = 'missing'; flag = true; } } set(keys, false);",
		"function set(k = keys) { k.value = 'missing'; } set();",
		"function set(k: typeof keys) { arguments[0].value = 'missing'; } set.apply(null, [keys]);",
		"const structuredClone = (k: typeof keys) => k; structuredClone(keys).value = 'missing';",
		"const map = new Map([['k', { value: 'id' }]]); const ref = map; ref.set('k', keys); map.get('k')!.value = 'missing';",
		"const index = { n: 1 }; index.n = 0; [keys, { value: 'id' }].slice(index.n)[0].value = 'missing';",
		"const list = [{ value: 'id' }, keys]; function reorder(xs: typeof list) { xs.reverse(); } reorder(list); list[0].value = 'missing';",
		"const list = [keys]; const first = list[0]; list[0] = { value: 'id' }; first.value = 'missing';",
		"[keys, { value: 'id' }].filter((_, i) => i === 0)[0].value = 'missing';",
		"function copy(k: { ref: typeof keys }) { return { ...k }; } copy.bind(null, { ref: keys })().ref.value = 'missing';",
		"const xs = [keys].map(k => ({ ...k })); xs.push(keys); xs[1].value = 'missing';",
		"const map = new Map([['a', keys]]); const k = { id: 'a' }; k.id = 'b'; map.set(k.id, { value: 'id' }); map.get('a')!.value = 'missing';",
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
	lookupError := func(code string) rule_tester.InvalidTestCase {
		return rule_tester.InvalidTestCase{Code: lookup + code, Errors: []rule_tester.InvalidTestCaseError{
			{Line: 3, Column: 31, EndLine: 3, EndColumn: 40, MessageId: "unnecessaryType"},
		}}
	}
	for _, code := range []string{
		"Object.prototype.hasOwnProperty.call(keys, 'value');",
		"function peek(k: typeof keys) { return k.value; } peek.call(null, keys); peek.apply(null, [keys]); Reflect.apply(peek, null, [keys]);",
		"function drop(...items: (typeof keys)[]) { items.shift(); } drop(keys);",
		"Object.assign(keys, { count: 1, value: 'id' });",
		"const xs = [keys, { value: 'id' }]; xs.shift(); xs[0].value = 'missing';",
		"function set(...xs: (typeof keys)[]) { xs[1].value = 'missing'; } set(keys, { value: 'id' });",
		"function set(k: typeof keys, enabled: boolean) { if (enabled) k.value = 'missing'; } set(keys, false); set({ value: 'id' }, true);",
		"declare function structuredClone<T>(x: T): T; structuredClone(keys).value = 'missing';",
		"const { ...copy } = keys; copy.value = 'missing';",
		"function pass(k: typeof keys) { return k; } pass(keys); pass({ value: 'id' }).value = 'missing';",
		"const [first] = [{ value: 'id' }, keys]; first.value = 'missing';",
		"const box = { keys, other: { value: 'id' } }; box.other.value = 'missing';",
		"[keys, { value: 'id' }].at(1)!.value = 'missing';",
		"[keys, { value: 'id' }].map(k => k)[1].value = 'missing';",
		"[keys].forEach(k => { k = { ...k }; k.value = 'missing'; });",
		"function peek(k: typeof keys) { return k.value; } peek.bind(null, keys)();",
		"function peek(k: typeof keys) { return k.value; } const read = peek.call.bind(peek); read(null, keys);",
		"function run(fn: (k: typeof keys) => void) { fn(keys); } run(k => void k.value);",
		"const map = new Map([['key', keys]]); const value = map.get('key')!.value;",
		"[keys].map(k => ({ ...k }))[0].value = 'missing';",
		"const list = [keys]; list[0] = { value: 'id' }; list.at(0)!.value = 'missing';",
		"[keys].filter(() => false).forEach(k => { k.value = 'missing'; });",
		"[keys, { value: 'id' }].filter((_, i) => i === 1)[0].value = 'missing';",
		"[keys, { value: 'id' }].find((_, i) => i === 1)!.value = 'missing';",
		"[keys, { value: 'id' }].slice(1)[0].value = 'missing';",
		"const map = new Map([['a', keys], ['b', { value: 'id' }]]); map.get('b')!.value = 'missing';",
		"const map = new Map([['k', keys]]); map.set('k', { value: 'id' }); map.get('k')!.value = 'missing';",
		"function set(k: typeof keys) { k.value = 'missing'; } const later = set.bind(null, keys);",
		"function copy(k: typeof keys) { return { ...k }; } const clone = copy.bind(null, keys); clone().value = 'missing';",
		"const source = { value: 'id' }; const alias = source; alias.value = 'id'; Object.assign(keys, source);",
		"const xs = [keys]; xs.push({ value: 'id' }); xs.shift(); xs[0].value = 'missing';",
		"function set(k: typeof keys, enabled: boolean) { if (!enabled) return; k.value = 'missing'; } set(keys, false);",
	} {
		invalid = append(invalid, lookupError(code))
	}
	invalid = append(invalid, rule_tester.InvalidTestCase{Code: `function first(items: string[]): string | undefined {
  const item = items[0];
  if (item === undefined) throw new Error();
  return item;
}`, Errors: []rule_tester.InvalidTestCaseError{
		{Line: 1, Column: 43, EndLine: 1, EndColumn: 52, MessageId: "unnecessaryType"},
	}})
	for _, test := range []struct{ key, expression string }{
		{`\ud83d`, "'🔑'[0]"},
		{`\udd11`, "'🔑'.slice(1)"},
		{`\ud83d`, "'🔑'.substring(1, 0)"},
		{"🔑", `'\ud83d'.concat('\udd11')`},
		{"id", "['id'].at(+'NaN')!"},
		{"id", "'id'.slice(Number.NaN)"},
	} {
		invalid = append(invalid, rule_tester.InvalidTestCase{
			Code: "declare const values: { '" + test.key + "': string; [key: string]: string };\n" +
				"function read(): string | undefined { return values[" + test.expression + "]; }",
			Errors: []rule_tester.InvalidTestCaseError{{Line: 2, Column: 27, EndLine: 2, EndColumn: 36, MessageId: "unnecessaryType"}},
		})
	}
	invalid = append(invalid,
		lookupError("const other: Record<string, string> = {}; delete other[keys.value];"),
		lookupError("function reset(k: typeof keys) { k.value = 'id'; } const args: [typeof keys] = [keys]; reset.apply(null, args);"),
		lookupError("function reset(k: typeof keys) { k.value = 'id'; } const args: [null, typeof keys] = [null, keys]; reset.call(...args);"),
		lookupError("function copy(this: { slot: typeof keys }, k: typeof keys) { this.slot.value = k.value; } copy.call({ slot: keys }, keys);"),
		lookupError("function pass(k: typeof keys) { return k; } Reflect.apply(pass, keys, [{ value: 'id' }]).value = 'missing';"),
		lookupError("function change(k: typeof keys) { k.value = 'missing'; } const later = change.bind(null, keys); void later;"),
		lookupError("function set(this: typeof keys, k: typeof keys) { this.value = 'missing'; } const run = set.bind({ value: 'id' }); run(keys);"),
		lookupError("const has = Object.prototype.hasOwnProperty.bind(keys); has('value');"),
		lookupError("function set(k: typeof keys) { k.value = 'missing'; } const args: [typeof keys] = [keys]; args[0] = { value: 'id' }; set.apply(null, args);"),
		lookupError("function copy(this: { slot: typeof keys }, k: typeof keys) { this.slot.value = k.value; } const other = { value: 'missing' }; copy.call({ slot: other }, keys); copy.call({ slot: keys }, other);"),
		lookupError("function set(k: typeof keys) { k.value = 'id'; } const pass = (fn: (k: typeof keys) => void) => fn; const run = pass.bind(null, set); run()(keys);"),
		lookupError("function copy(this: { slot: typeof keys }, k: typeof keys) { arguments[0] = { value: 'missing' }; this.slot.value = k.value; } copy.call({ slot: keys }, keys);"),
		lookupError("function set(k: typeof keys) { k.value = 'missing'; } const args: [typeof keys] = [keys]; args.push({ value: 'id' }); args.shift(); set.apply(null, args);"),
		lookupError("function set(this: typeof keys, k: typeof keys) { this.value = 'missing'; } const run = set.bind({ value: 'id' }); run(keys); run(keys);"),
		lookupError("[{ value: 'id' }, keys].map(k => ({ k }))[0].k.value = 'missing';"),
		lookupError("const other = { value: 'missing' }; Object.assign(other, keys); Object.assign(keys, other);"),
		lookupError("function set(k: typeof keys, enabled: boolean) { if (Boolean(enabled)) return; k.value = 'missing'; } set(keys, true);"),
		lookupError("function set(k: typeof keys, n: number) { n > 1 && (k.value = 'missing'); } set(keys, 0);"),
	)
	valid = append(valid,
		rule_tester.ValidTestCase{Code: `declare const values: { '\ud83d': string; [key: string]: string };
function read(): string | undefined { return values['🔑'[1]]; }`},
		rule_tester.ValidTestCase{Code: values + `function read(): string | undefined { return values[['id'].at(-2)!]; }`},
	)
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.minimal.json", t, &NoMisleadingReturnTypeRule, valid, invalid)
}
