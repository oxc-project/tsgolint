package no_misleading_return_type

import (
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
