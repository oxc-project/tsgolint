package main

import (
	"bytes"
	"log"
	"os"
	"strings"
	"testing"

	"github.com/microsoft/TypeScript/tsc/shim/tspath"
	"github.com/microsoft/TypeScript/tsc/shim/vfs"
	"github.com/microsoft/TypeScript/tsc/shim/vfs/osvfs"
)

type caseSensitivityFS struct {
	vfs.FS
	caseSensitive bool
}

func (fs caseSensitivityFS) CaseSensitivity() tspath.CaseSensitivity {
	if fs.caseSensitive {
		return tspath.CaseSensitive
	}
	return tspath.CaseInsensitive
}

func TestOverlayFSFileNameCasing(t *testing.T) {
	for _, caseSensitive := range []bool{false, true} {
		name := "case-insensitive"
		if caseSensitive {
			name = "case-sensitive"
		}
		t.Run(name, func(t *testing.T) {
			overlay := newOverlayFS(caseSensitivityFS{osvfs.FS(), caseSensitive}, map[string]string{
				"/virtual/Project/File.ts": "editor content",
			}, "/virtual")
			path := tspath.RootedFilePathFromAbsolute("/virtual/project/file.ts")
			if got := overlay.FileExists(path); got != !caseSensitive {
				t.Errorf("FileExists(%q) = %v", path.AsString(), got)
			}
			content, ok := overlay.ReadFile(path)
			if ok != !caseSensitive || (ok && content != "editor content") {
				t.Errorf("ReadFile(%q) = %q, %v", path.AsString(), content, ok)
			}
		})
	}
}

func TestOverlayFS(t *testing.T) {
	baseFS := osvfs.FS()
	overrides := map[string]string{
		"/tmp/test.ts": "const x: number = 42;",
	}

	overlay := newOverlayFS(baseFS, overrides, "/tmp")

	path := tspath.RootedFilePathFromAbsolute("/tmp/test.ts")
	content, ok := overlay.ReadFile(path)
	if !ok {
		t.Fatal("Expected to read overridden file")
	}

	if content != "const x: number = 42;" {
		t.Errorf("Expected 'const x: number = 42;', got %q", content)
	}

	if !overlay.FileExists(path) {
		t.Error("Expected file to exist")
	}

	if overlay.CaseSensitivity() != baseFS.CaseSensitivity() {
		t.Error("Expected CaseSensitivity to match base FS")
	}
}

func TestOverlayFSFallthrough(t *testing.T) {
	baseFS := osvfs.FS()
	overrides := map[string]string{
		"/tmp/override.ts": "overridden",
	}

	overlay := newOverlayFS(baseFS, overrides, "/tmp")

	exists := overlay.FileExists(tspath.RootedFilePathFromAbsolute("/nonexistent/file.ts"))
	if exists {
		t.Error("Expected non-overridden non-existent file to not exist")
	}
}

func TestOverlayFSRelativeOverrideKey(t *testing.T) {
	// Override keys are resolved against the working directory, as the
	// payload's file paths are.
	overlay := newOverlayFS(osvfs.FS(), map[string]string{
		"nested/file.ts": "editor content",
	}, "/repo")

	content, ok := overlay.ReadFile(tspath.RootedFilePathFromAbsolute("/repo/nested/file.ts"))
	if !ok || content != "editor content" {
		t.Errorf("ReadFile(\"/repo/nested/file.ts\") = %q, %v", content, ok)
	}
}

func TestOverlayFSOverrideKeysNamingTheSameFile(t *testing.T) {
	// The keys are walked in byte order, so "file.ts" wins over "/repo/file.ts"
	// and "./file.ts".
	overlay := newOverlayFS(osvfs.FS(), map[string]string{
		"./file.ts":     "dot slash",
		"/repo/file.ts": "absolute",
		"file.ts":       "bare",
	}, "/repo")

	content, ok := overlay.ReadFile(tspath.RootedFilePathFromAbsolute("/repo/file.ts"))
	if !ok || content != "bare" {
		t.Errorf("ReadFile(\"/repo/file.ts\") = %q, %v, expected %q", content, ok, "bare")
	}
}

func TestOverlayFSOverrideKeyCollisionLogging(t *testing.T) {
	for _, testCase := range []struct {
		name            string
		overrides       map[string]string
		expectedWarning string
	}{
		{
			name: "different contents are worth a warning",
			overrides: map[string]string{
				"/repo/file.ts": "absolute",
				"file.ts":       "bare",
			},
			expectedWarning: `WARNING: source overrides "/repo/file.ts" and "file.ts" name the same file with different contents: "file.ts" wins`,
		},
		{
			name: "identical contents are not",
			overrides: map[string]string{
				"/repo/file.ts": "same",
				"file.ts":       "same",
			},
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			var logged bytes.Buffer
			log.SetOutput(&logged)
			t.Cleanup(func() { log.SetOutput(os.Stderr) })

			newOverlayFS(osvfs.FS(), testCase.overrides, "/repo")

			if testCase.expectedWarning == "" {
				// The debug line this may log depends on OXC_LOG.
				if strings.Contains(logged.String(), "WARNING") {
					t.Errorf("expected no warning, got %q", logged.String())
				}

				return
			}
			if !strings.Contains(logged.String(), testCase.expectedWarning) {
				t.Errorf("expected %q to contain %q", logged.String(), testCase.expectedWarning)
			}
		})
	}
}

func TestOverlayFSCaseInsensitiveCollision(t *testing.T) {
	overlay := newOverlayFS(caseSensitivityFS{osvfs.FS(), false}, map[string]string{
		"/repo/File.ts": "first",
		"file.ts":       "last",
	}, "/repo")

	path := tspath.RootedFilePathFromAbsolute("/repo/FILE.ts")
	content, ok := overlay.ReadFile(path)
	if !ok || content != "last" || !overlay.FileExists(path) {
		t.Errorf("case-insensitive override = %q, %v", content, ok)
	}
}
