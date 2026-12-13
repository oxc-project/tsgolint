package linter

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/bundled"
	"github.com/microsoft/typescript-go/shim/checker"
	"github.com/microsoft/typescript-go/shim/compiler"
	"github.com/microsoft/typescript-go/shim/vfs/osvfs"
	"github.com/typescript-eslint/tsgolint/internal/diagnostic"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/utils"

	"gotest.tools/v3/assert"
)

// The compiler clamps the checker pool to the program's file count, so the
// tsconfig program uses noLib and more source files than any count under test.
const checkerCountFixtureFiles = 6

func writeCheckerCountFixture(t *testing.T) (rootDir string, workload Workload) {
	t.Helper()
	rootDir, err := filepath.EvalSymlinks(t.TempDir())
	assert.NilError(t, err)

	configPath := filepath.Join(rootDir, "project", "tsconfig.json")
	assert.NilError(t, os.MkdirAll(filepath.Dir(configPath), 0o755))
	assert.NilError(t, os.WriteFile(configPath, []byte(`{"compilerOptions":{"checkers":3,"noLib":true,"types":[]},"include":["*.ts"]}`), 0o644))
	assert.NilError(t, os.MkdirAll(filepath.Join(rootDir, "loose"), 0o755))

	workload = Workload{Programs: map[string][]string{configPath: nil}}
	for i := range checkerCountFixtureFiles {
		projectFile := filepath.Join(rootDir, "project", fmt.Sprintf("file%d.ts", i))
		assert.NilError(t, os.WriteFile(projectFile, fmt.Appendf(nil, "export const value%d = %d;\n", i, i), 0o644))
		workload.Programs[configPath] = append(workload.Programs[configPath], projectFile)

		looseFile := filepath.Join(rootDir, "loose", fmt.Sprintf("file%d.ts", i))
		assert.NilError(t, os.WriteFile(looseFile, fmt.Appendf(nil, "export const loose%d = %d;\n", i, i), 0o644))
		workload.UnmatchedFiles = append(workload.UnmatchedFiles, looseFile)
	}
	return rootDir, workload
}

// TestRunLinterCheckerCountOverride runs the linter as a normal invocation does
// and counts the checkers in the pool of each program the rules ran against.
func TestRunLinterCheckerCountOverride(t *testing.T) {
	for _, tc := range []struct {
		name             string
		env              string
		tsconfigCheckers int
		inferredCheckers int
	}{
		{name: "unset keeps tsconfig and default", env: "", tsconfigCheckers: 3, inferredCheckers: 4},
		{name: "override", env: "2", tsconfigCheckers: 2, inferredCheckers: 2},
		{name: "override is clamped to file count", env: "8", tsconfigCheckers: checkerCountFixtureFiles, inferredCheckers: 8},
		{name: "zero is ignored", env: "0", tsconfigCheckers: 3, inferredCheckers: 4},
		{name: "non-numeric is ignored", env: "two", tsconfigCheckers: 3, inferredCheckers: 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("OXLINT_TSGOLINT_CHECKERS", tc.env)
			rootDir, workload := writeCheckerCountFixture(t)

			var mu sync.Mutex
			programs := map[*compiler.Program]string{}
			err := RunLinter(RunLinterOptions{
				LogLevel:         utils.LogLevelNormal,
				CurrentDirectory: rootDir,
				Workload:         workload,
				Workers:          checkerCountFixtureFiles,
				FS:               bundled.WrapFS(osvfs.FS()),
				GetRulesForFile: func(sourceFile *ast.SourceFile) []ConfiguredRule {
					return []ConfiguredRule{{
						Name: "record-checker",
						Run: func(ctx rule.RuleContext) rule.RuleListeners {
							mu.Lock()
							defer mu.Unlock()
							programs[ctx.Program] = filepath.Base(filepath.Dir(ctx.SourceFile.FileName()))
							return nil
						},
					}}
				},
				OnRuleDiagnostic: func(d rule.RuleDiagnostic) {},
				OnInternalDiagnostic: func(d diagnostic.Internal) {
					t.Errorf("unexpected internal diagnostic: %s: %s", d.Description, d.Help)
				},
			})
			assert.NilError(t, err)
			assert.Equal(t, len(programs), 2)

			poolSizes := map[string]int{}
			for program, dir := range programs {
				program.ForEachCheckerParallel(func(idx int, ch *checker.Checker) {
					mu.Lock()
					defer mu.Unlock()
					poolSizes[dir]++
				})
			}
			assert.DeepEqual(t, poolSizes, map[string]int{
				"project": tc.tsconfigCheckers,
				"loose":   tc.inferredCheckers,
			})
		})
	}
}
