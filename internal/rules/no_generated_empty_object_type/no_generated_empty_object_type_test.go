package no_generated_empty_object_type

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

// Ported from typescript-eslint at 370cbe57d (PR #12854).
func TestNoGeneratedEmptyObjectTypeRule(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.minimal.json", t, &NoGeneratedEmptyObjectTypeRule, []rule_tester.ValidTestCase{
		{Code: `type Constructor = new () => object; type Alias = Exclude<Constructor, undefined>;`},
		{Code: `type Data = { a: string }; type Result = (Omit<Data, 'a'>) & { b: number };`},

		{Code: `
type Data = { name: string; num: number };
type Expected = Omit<Data, 'name'>;
    `},
		{Code: `
type Data = { name: string; num: number };
declare function doSomething<T extends Omit<Data, 'name'>>(param: T): void;
    `},
		{Code: `
type Names = Array<string>;
    `},
		{Code: `
type Empty = {};
    `},
		{Code: `
type Explicit = {} | { value: number };
    `},
		{Code: `
interface Empty {}
type Alias = Empty;
    `},
		{Code: `
class Empty {}
type Alias = Empty;
    `},
		{Code: `
type Dictionary = Record<string, never>;
    `},
		{Code: `
type Callable = () => void;
type Aliased = Exclude<Callable, undefined>;
    `},
		{Code: `
type Data = { name: string; num: number };
type NullableData = null | Data;
type Intersected = Omit<NullableData, 'name'> & { other: string };
    `},
		{Code: `
type Data = { name: string; value: number };
type Data2 = { name: string };
type DistributiveOmit<T, K extends PropertyKey> = T extends unknown
  ? Omit<T, K>
  : never;
type Expected = DistributiveOmit<Data | Data2, 'name'> & {
  other: string;
};
    `},
		{Code: `
declare function getEnumNames<T extends string>(
  myEnum: Record<T, unknown>,
): T[];
    `},
		{Code: `
type MakeRequired<Base, Key extends keyof Base> = Omit<Base, Key> &
  Required<Record<Key, NonNullable<Base[Key]>>>;
    `},
		{Code: `
type Emptied<T> = Omit<T, keyof T>;
    `},
		{Code: `
type Keys<T> = T extends infer U ? keyof U : never;
type Mapped<T extends object> = { [Key in Keys<T>]: Key };
type Referenced<T extends object> = Mapped<T>;
    `},
		{Code: `
type Keys<T> = T extends infer U ? keyof U : never;
type Mapped<T extends object> = { [Key in Keys<T>]: Key };
type Indexed<T extends object> = Mapped<T>[Keys<T>];
    `},
		{Code: `
type Keys<T> = T extends infer U ? keyof U : never;
type Remapped<T extends object> = {
  [Key in Keys<T> as ` + "`" + `get${string & Key}` + "`" + `]: () => void;
};
type Referenced<T extends object> = Remapped<T>;
    `},
		{Code: `
type Keys<T> = T extends infer U ? keyof U : never;
type ReadonlyMapped<T extends object> = { readonly [Key in Keys<T>]: number };
type Referenced<T extends object> = ReadonlyMapped<T>;
    `},
		{Code: `
interface Table {
  row: {};
}
declare function update<T extends Table>(values: Partial<T['row']>): void;
    `},
		{Code: `
interface Empty<T> {}
type Alias = Empty<string>;
    `},
		{Code: `
class Phantom<T> {}
type Alias = Phantom<string>;
    `},
		{Code: `
interface Empty<T> {}
type Union = Empty<number> | string;
    `},
		{Code: `
interface Empty<T> {}
interface Derived<T> extends Empty<T> {}
type Alias = Derived<string>;
    `},
		{Code: `
interface Empty<T = string> {}
type Both = Empty & Empty;
    `},
		{Code: `
interface Empty<T> {}
type NonNull = Exclude<Empty<string> | null, null>;
    `},
		{Code: `
interface Empty<T> {}
type Data = { a: string };
type Combined = Empty<string> & Omit<Data, 'a'>;
    `},
		{Code: `
type Data = { a: string };
type Result = (Omit<Data, 'a'> & Omit<Data, 'a'>) & { b: number };
    `},
		{Code: `
type Data = { a: string };
type Result = (Omit<Data, 'a'> | { c: number }) & { b: number };
    `},
		{Code: `
type Data = { a: string };
type Result = ((Omit<Data, 'a'> & Omit<Data, 'a'>) | { c: number }) & { b: number };
    `},
		{Code: `
type Result = Record<never, string> & { b: number };
    `},
		{Code: `
type Result = Exclude<unknown, never>;
    `},
		{Code: `
type Result = Exclude<any, never>;
    `},
		{Code: `
type Data = { a: string };
type Result = Omit<Data, 'a'> & any;
    `},
		{Code: `
type Data = { a: string };
type Result = Omit<Data, 'a'> & never;
    `},
		{Code: `
type Marker = ThisType<{ a: number }>;
    `},
		{Code: `
interface Empty<T> {}
type Alias<T> = Empty<T>;
type Result = Alias<string>;
    `},
		{Code: `
const Phantom = class<T> {};
type Result = InstanceType<typeof Phantom>;
    `},
		{Code: `
interface Empty<T> {}
namespace Empty {
  export const value = 1;
}
type Result = Empty<string>;
    `},
		{Code: `
type Data = { a: string };
interface Foo<T> extends Omit<Data, 'a'> {}
type Result = Foo<string>;
    `},
		{Code: `
type Data = { a: string };
class Foo implements Omit<Data, 'a'> {}
    `},
		{Code: `
interface Empty<T> {}
type Result = Empty<string> & Empty<number>;
    `},
		{Code: `
interface Table {
  row: {};
  col: {};
}
declare function update<T extends Table>(
  values: Partial<T['row']> & Partial<T['col']>,
): void;
    `},
		{Code: `
type Data = { a: string };
type Result = Omit<Data, 'a'> & (string & {});
    `},
		{Code: `
interface Box<T> {}
type Data = { a: string };
type Result = Box<Omit<Data, 'a'> & { b: number }>;
    `},
	}, []rule_tester.InvalidTestCase{
		{Code: `
type Data = { name: string; num: number };
type NullableData = null | Data;
type Unexpected = Omit<NullableData, 'name'>;
      `, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "noGeneratedEmptyObjectType", Column: 19, EndColumn: 45, EndLine: 4, Line: 4}}},
		{Code: `
type Data = { name: string; num: number };
type NullableData = null | Data;
function doSomething<T extends Omit<NullableData, 'name'>>(param: T) {}
      `, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "noGeneratedEmptyObjectType", Column: 32, EndColumn: 58, EndLine: 4, Line: 4}}},
		{Code: `
type Data = { name: string; num: number };
type Unexpected = Pick<Data, never>;
      `, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "noGeneratedEmptyObjectType", Column: 19, EndColumn: 36, EndLine: 3, Line: 3}}},
		{Code: `
type Unexpected = NonNullable<unknown>;
      `, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "noGeneratedEmptyObjectType", Column: 19, EndColumn: 39, EndLine: 2, Line: 2}}},
		{Code: `
type Data = { name: string; num: number };
type NullableData = null | Data;
declare const unexpected: Omit<NullableData, 'name'>;
      `, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "noGeneratedEmptyObjectType", Column: 27, EndColumn: 53, EndLine: 4, Line: 4}}},
		{Code: `
type Data = { name: string; num: number };
type NullableData = null | Data;
type Unexpected = Omit<NullableData, 'name'>;
type Referencing = Unexpected;
      `, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "noGeneratedEmptyObjectType", Column: 19, EndColumn: 45, EndLine: 4, Line: 4}}},
		{Code: `
type Data = { name: string; num: number };
type NullableData = null | Data;
type Unexpected = Array<Omit<NullableData, 'name'>>;
      `, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "noGeneratedEmptyObjectType", Column: 25, EndColumn: 51, EndLine: 4, Line: 4}}},
		{Code: `
type Data = { name: string; value: number };
type Data2 = { name: string };
type DistributiveOmit<T, K extends PropertyKey> = T extends unknown
  ? Omit<T, K>
  : never;
type Unexpected = DistributiveOmit<Data | Data2, 'name'>;
      `, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "noGeneratedEmptyObjectType", Column: 19, EndColumn: 57, EndLine: 7, Line: 7}}},
		{Code: `
type Data = { a: string };
type Unexpected = Omit<Data, 'a'> & Omit<Data, 'a'>;
      `, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "noGeneratedEmptyObjectType", Column: 19, EndColumn: 52, EndLine: 3, Line: 3}}},
		{Code: `
declare function pickNone<T>(value: Pick<T, never>): void;
      `, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "noGeneratedEmptyObjectType", Column: 37, EndColumn: 51, EndLine: 2, Line: 2}}},
		{Code: `
type GenericEmpty<T> = Omit<{ a: T }, 'a'>;
type Unexpected = GenericEmpty<string>;
      `, Errors: []rule_tester.InvalidTestCaseError{
			{MessageId: "noGeneratedEmptyObjectType", Column: 24, EndColumn: 43, EndLine: 2, Line: 2},
			{MessageId: "noGeneratedEmptyObjectType", Column: 19, EndColumn: 39, EndLine: 3, Line: 3},
		}},
		{Code: `
type GenericOmit<T, K extends keyof T> = Omit<T, K>;
type Unexpected = GenericOmit<{ a: string }, 'a'>;
      `, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "noGeneratedEmptyObjectType", Column: 19, EndColumn: 50, EndLine: 3, Line: 3}}},
		{Code: `
type Data1 = { a: string };
type Data2 = { b: number };
type Unexpected = Omit<Data1, 'a'> & Omit<Data2, 'b'>;
      `, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "noGeneratedEmptyObjectType", Column: 19, EndColumn: 54, EndLine: 4, Line: 4}}},
		{Code: `
interface Box<T> {}
type Data = { a: string };
type Unexpected = Box<Omit<Data, 'a'>>;
      `, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "noGeneratedEmptyObjectType", Column: 23, EndColumn: 38, EndLine: 4, Line: 4}}},
		{Code: `
type Data = { a: string };
type Unexpected = (Omit<Data, 'a'> & Omit<Data, 'a'>) & Omit<Data, 'a'>;
      `, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "noGeneratedEmptyObjectType", Column: 19, EndColumn: 72, EndLine: 3, Line: 3}}},
		{Code: `
type Data = { a: string };
type Unexpected = Omit<Data, 'a'> & (Omit<Data, 'a'> & Omit<Data, 'a'>);
      `, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "noGeneratedEmptyObjectType", Column: 19, EndColumn: 72, EndLine: 3, Line: 3}}},
		{Code: `
type Data = { a: string };
type Unexpected = (Omit<Data, 'a'> | { c: number });
      `, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "noGeneratedEmptyObjectType", Column: 20, EndColumn: 35, EndLine: 3, Line: 3}}},
		{Code: `
type Data = { a: string };
type Unexpected = ((Omit<Data, 'a'>));
      `, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "noGeneratedEmptyObjectType", Column: 21, EndColumn: 36, EndLine: 3, Line: 3}}},
		{Code: `
type Data = { a: string };
type Unexpected = (Omit<Data, 'a'> | { c: number }) & Omit<Data, 'a'>;
      `, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "noGeneratedEmptyObjectType", Column: 19, EndColumn: 70, EndLine: 3, Line: 3}}},
		{Code: `
type Data = { a: string };
type Unexpected = (Omit<Data, 'a'> | number) & (Omit<Data, 'a'> | string);
      `, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "noGeneratedEmptyObjectType", Column: 19, EndColumn: 74, EndLine: 3, Line: 3}}},
		{Code: `
type Data = { a: string };
type Unexpected = (Omit<Data, 'a'> | { c: number }) & Record<never, string>;
      `, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "noGeneratedEmptyObjectType", Column: 19, EndColumn: 76, EndLine: 3, Line: 3}}},
		{Code: `
type Data = { a: string };
type Unexpected = (Omit<Data, 'a'> & Omit<Data, 'a'>) | { b: number };
      `, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "noGeneratedEmptyObjectType", Column: 20, EndColumn: 53, EndLine: 3, Line: 3}}},
		{Code: `
type Data = { a: string };
type Unexpected = Array<Omit<Data, 'a'>> & { b: number };
      `, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "noGeneratedEmptyObjectType", Column: 25, EndColumn: 40, EndLine: 3, Line: 3}}},
		{Code: `
interface Empty<T> {}
type Unexpected = Partial<Empty<string>>;
      `, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "noGeneratedEmptyObjectType", Column: 19, EndColumn: 41, EndLine: 3, Line: 3}}},
		{Code: `
interface Empty<T> {}
type Unexpected = Readonly<Empty<string>>;
      `, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "noGeneratedEmptyObjectType", Column: 19, EndColumn: 42, EndLine: 3, Line: 3}}},
		{Code: `
type Data = { a: string };
type Unexpected = Omit<Data, 'a'> & unknown;
      `, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "noGeneratedEmptyObjectType", Column: 19, EndColumn: 44, EndLine: 3, Line: 3}}},
		{Code: `
type Data1 = { a: string };
type Data2 = { b: number };
type Unexpected = (Omit<Data1, 'a'> | Omit<Data2, 'b'>) & unknown;
      `, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "noGeneratedEmptyObjectType", Column: 19, EndColumn: 66, EndLine: 4, Line: 4}}},
		{Code: `
type Data = { a: string };
type Unexpected =
  | ((Omit<Data, 'a'> | { c: number }) & { b: number })
  | Omit<Data, 'a'>;
      `, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "noGeneratedEmptyObjectType", Column: 5, EndColumn: 20, EndLine: 5, Line: 5}}},
		{Code: `
declare function pickNone<T, U>(value: Pick<T, never> & Pick<U, never>): void;
      `, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "noGeneratedEmptyObjectType", Column: 40, EndColumn: 71, EndLine: 2, Line: 2}}},
		{Code: `
type Data = { a: string };
type Unexpected = [Omit<Data, 'a'>] & [unknown];
      `, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "noGeneratedEmptyObjectType", Column: 20, EndColumn: 35, EndLine: 3, Line: 3}}},
		{Code: `
type Data = { a: string };
type Unexpected = ((x: Omit<Data, 'a'>) => void) & { b: number };
      `, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "noGeneratedEmptyObjectType", Column: 24, EndColumn: 39, EndLine: 3, Line: 3}}},
		{Code: `
interface Box<T> {}
type Data = { a: string };
type Unexpected = Box<Omit<Data, 'a'> & Omit<Data, 'a'>>;
      `, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "noGeneratedEmptyObjectType", Column: 23, EndColumn: 56, EndLine: 4, Line: 4}}},
	})
}
