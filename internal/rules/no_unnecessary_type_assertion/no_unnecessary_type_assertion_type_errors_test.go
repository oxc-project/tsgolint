package no_unnecessary_type_assertion

import (
	"sync"
	"testing"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/bundled"
	"github.com/microsoft/typescript-go/shim/tspath"
	"github.com/microsoft/typescript-go/shim/vfs/cachedvfs"
	"github.com/microsoft/typescript-go/shim/vfs/osvfs"
	"github.com/typescript-eslint/tsgolint/internal/diagnostic"
	"github.com/typescript-eslint/tsgolint/internal/linter"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
	"github.com/typescript-eslint/tsgolint/internal/utils"

	"gotest.tools/v3/assert"
)

// Reporting TypeScript's own type errors alongside lint diagnostics checks every
// file before the rules run, which leaves the contextually inferred signature of
// every call cached on its node. Rules must not report differently because of it.
func runRuleWithTypeErrors(t *testing.T, code string, reportSemantic bool) []rule.RuleDiagnostic {
	t.Helper()

	rootDir := fixtures.GetRootDir()
	filePath := tspath.ResolvePath(rootDir, "type-errors.ts")

	fs := utils.NewOverlayVFS(cachedvfs.From(bundled.WrapFS(osvfs.FS())), map[string]string{filePath: code})
	host := utils.CreateCompilerHost(rootDir, fs)
	program, _, err := utils.CreateProgram(true, fs, rootDir, "tsconfig.minimal.json", host, false)
	assert.NilError(t, err, "couldn't create program")

	var mu sync.Mutex
	diagnostics := make([]rule.RuleDiagnostic, 0, 1)

	err = linter.RunLinterOnProgram(linter.RunLinterOnProgramOptions{
		LogLevel: utils.LogLevelNormal,
		Program:  program,
		Files:    []*ast.SourceFile{program.GetSourceFile(filePath)},
		Workers:  1,
		GetRulesForFile: func(sourceFile *ast.SourceFile) []linter.ConfiguredRule {
			return []linter.ConfiguredRule{{
				Name: NoUnnecessaryTypeAssertionRule.Name,
				Run: func(ctx rule.RuleContext) rule.RuleListeners {
					return NoUnnecessaryTypeAssertionRule.Run(ctx, nil)
				},
			}}
		},
		OnDiagnostic: func(d rule.RuleDiagnostic) {
			mu.Lock()
			defer mu.Unlock()
			diagnostics = append(diagnostics, d)
		},
		OnInternalDiagnostic: func(d diagnostic.Internal) {},
		Fixes:                linter.Fixes{Fix: true, FixSuggestions: true},
		TypeErrors:           linter.TypeErrors{ReportSyntactic: false, ReportSemantic: reportSemantic},
	})
	assert.NilError(t, err, "error running linter")

	return diagnostics
}

func TestTaggedTemplateAssertionsWithSemanticDiagnostics(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		code      string
		messageID string
		fixes     int
	}{
		{
			name: "inferred type argument",
			code: `
interface Base { id: string }
interface Derived extends Base { extra: number }
declare const query: { <T extends Base = Base>(strings: TemplateStringsArray): T };
const result = query` + "`id`" + ` as Derived;
export const extra = result.extra;
`,
			messageID: "contextuallyInferredTypeArguments",
		},
		{
			name: "explicit type argument",
			code: `
declare const query: { <T>(strings: TemplateStringsArray): T };
export const result = query<string>` + "`id`" + ` as string;
`,
			messageID: "unnecessaryAssertion",
			fixes:     1,
		},
		{
			name: "selected overload is not generic",
			code: `
declare const query: {
  (strings: TemplateStringsArray): string;
  <T>(strings: TemplateStringsArray): T;
};
export const result = query` + "`id`" + ` as string;
`,
			messageID: "unnecessaryAssertion",
			fixes:     1,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			for _, reportSemantic := range []bool{false, true} {
				name := "lint only"
				if reportSemantic {
					name = "with semantic diagnostics"
				}
				t.Run(name, func(t *testing.T) {
					diagnostics := runRuleWithTypeErrors(t, test.code, reportSemantic)
					assert.Equal(t, len(diagnostics), 1)
					assert.Equal(t, diagnostics[0].Message.Id, test.messageID)
					assert.Equal(t, len(diagnostics[0].Fixes()), test.fixes)
				})
			}
		})
	}
}
