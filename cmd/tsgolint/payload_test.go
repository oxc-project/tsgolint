package main

import (
	"testing"

	"github.com/microsoft/TypeScript/tsc/shim/tspath"

	"gotest.tools/v3/assert"
)

func TestResolveConfigFiles(t *testing.T) {
	const cwd = "/repo"
	path := func(fileName string) tspath.PathKey {
		return tspath.CaseSensitive.PathKey(tspath.RootedFilePathFromAbsolute(fileName).AsPath())
	}

	configOf := func(filePaths ...string) headlessConfig {
		return headlessConfig{
			FilePaths: filePaths,
			Rules:     []headlessRule{{Name: "no-floating-promises"}},
		}
	}

	for _, testCase := range []struct {
		name    string
		configs []headlessConfig
		// expectedFiles are the files to lint, in the order they should be
		// handed to the tsconfig resolver.
		expectedFiles []string
	}{
		{
			name: "a file listed by several config groups is only resolved once",
			configs: []headlessConfig{
				configOf("/repo/a.ts"),
				configOf("a.ts", "/repo/b.ts"),
			},
			expectedFiles: []string{"/repo/a.ts", "/repo/b.ts"},
		},
		{
			name:          "a relative path is resolved against the working directory",
			configs:       []headlessConfig{configOf("a.ts", "./nested/b.ts")},
			expectedFiles: []string{"/repo/a.ts", "/repo/nested/b.ts"},
		},
		{
			name:          "absolute paths are kept",
			configs:       []headlessConfig{configOf("/repo/a.ts", "/repo/nested/b.ts")},
			expectedFiles: []string{"/repo/a.ts", "/repo/nested/b.ts"},
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			resolved := resolveConfigFiles(testCase.configs, cwd, tspath.CaseSensitive)

			assert.Equal(t, len(resolved.normalizedFiles), len(testCase.expectedFiles), "unexpected resolved files")
			for i, fileName := range testCase.expectedFiles {
				assert.Equal(t, resolved.normalizedFiles[i], fileName, "unexpected resolved file at %d", i)
			}

			assert.Equal(t, len(resolved.fileConfigs), len(testCase.expectedFiles), "unexpected linted files")
			for _, fileName := range testCase.expectedFiles {
				rules, ok := resolved.fileConfigs[path(fileName)]
				assert.Assert(t, ok, "%s should be linted", fileName)
				assert.Equal(t, len(rules), 1, "%s should be linted with its config group's rules", fileName)
			}
		})
	}
}

func TestResolveConfigFilesCaseInsensitiveLastConfigWins(t *testing.T) {
	configs := []headlessConfig{
		{FilePaths: []string{"./File.ts"}, Rules: []headlessRule{{Name: "first"}}},
		{FilePaths: []string{"/repo/file.ts"}, Rules: []headlessRule{{Name: "last"}}},
	}
	resolved := resolveConfigFiles(configs, "/repo", tspath.CaseInsensitive)

	assert.DeepEqual(t, resolved.normalizedFiles, []string{"/repo/File.ts"})
	key := tspath.CaseInsensitive.PathKey(tspath.RootedFilePathFromAbsolute("/repo/FILE.ts").AsPath())
	assert.Equal(t, len(resolved.fileConfigs), 1)
	assert.Equal(t, resolved.fileConfigs[key][0].Name, "last")
}
