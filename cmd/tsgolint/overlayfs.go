package main

import (
	"log"
	"maps"
	"slices"

	"github.com/microsoft/TypeScript/tsc/shim/tspath"
	"github.com/microsoft/TypeScript/tsc/shim/vfs"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

// TODO: overrides are invisible to DirectoryExists and GetAccessibleEntries,
// unlike in utils.OverlayVFS, which this should be modeled on.
type overlayFS struct {
	vfs.FS
	overrides map[tspath.PathKey]string
}

func newOverlayFS(underlying vfs.FS, overrides map[string]string, cwd string) vfs.FS {
	fs := &overlayFS{
		FS:        underlying,
		overrides: make(map[tspath.PathKey]string, len(overrides)),
	}
	directory := tspath.RootedDirectoryPathFromAbsolute(cwd)

	// Several keys can name the same file, in which case a single override
	// must win. The keys are walked in byte order and the last one wins, so
	// that the same payload always resolves to the same contents.
	keptKeys := make(map[tspath.PathKey]string, len(overrides))
	for _, key := range slices.Sorted(maps.Keys(overrides)) {
		path := fs.CaseSensitivity().PathKey(directory.ResolveFile(key).AsPath())

		if kept, collides := keptKeys[path]; collides {
			if overrides[kept] != overrides[key] {
				log.Printf("WARNING: source overrides %q and %q name the same file with different contents: %q wins", kept, key, key)
			} else if utils.GetLogLevel() == utils.LogLevelDebug {
				log.Printf("Source overrides %q and %q name the same file: %q wins", kept, key, key)
			}
		}

		keptKeys[path] = key
		fs.overrides[path] = overrides[key]
	}

	return fs
}

func (o *overlayFS) FileExists(path tspath.RootedFilePath) bool {
	if _, ok := o.overrides[o.CaseSensitivity().PathKey(path.AsPath())]; ok {
		return true
	}
	return o.FS.FileExists(path)
}

func (o *overlayFS) ReadFile(path tspath.RootedFilePath) (string, bool) {
	if content, ok := o.overrides[o.CaseSensitivity().PathKey(path.AsPath())]; ok {
		return content, true
	}
	return o.FS.ReadFile(path)
}
