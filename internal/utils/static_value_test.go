package utils

import (
	"strings"
	"testing"

	"github.com/microsoft/TypeScript/tsc/shim/tspath"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
	"gotest.tools/v3/assert"
)

func TestGetStaticStringValue(t *testing.T) {
	root := fixtures.GetRootDir()
	path := tspath.ResolvePath(root, "file.ts")
	half := "const half = '" + strings.Repeat("0", 32<<10) + "';\n"
	for _, test := range []struct {
		name, code, want string
		known            bool
	}{
		{"long addition", half + "'id' + +(half + half + '0');", "id0", true},
		{"long template", half + "'id' + +`${half}${half}0`;", "id0", true},
		{"global write", "var method = 'catch'; globalThis.method = 'then'; method;", "", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			fs := NewOverlayVFSForFile(path, test.code)
			program, _, err := CreateProgram(true, fs, root, "tsconfig.minimal.json", CreateCompilerHost(fs), false)
			assert.NilError(t, err)
			tc, done := program.GetTypeChecker(t.Context())
			defer done()
			file := program.GetSourceFile(tspath.RootedFilePathFromAbsolute(path))
			stmts := file.Statements.Nodes
			value, ok := GetStaticStringValue(tc, stmts[len(stmts)-1].Expression())
			assert.Equal(t, ok, test.known)
			assert.Equal(t, value, test.want)
		})
	}
}
