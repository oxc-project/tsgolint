package main

import (
	"github.com/microsoft/TypeScript/tsc/shim/tspath"
	"github.com/microsoft/TypeScript/tsc/shim/vfs"
)

type overlayFS struct {
	vfs.FS
	overrides map[string]string
}

func newOverlayFS(underlying vfs.FS, overrides map[string]string) vfs.FS {
	fs := &overlayFS{
		FS:        underlying,
		overrides: make(map[string]string, len(overrides)),
	}
	for path, content := range overrides {
		fs.overrides[fs.CaseSensitivity().Canonicalize(tspath.NormalizePath(path))] = content
	}
	return fs
}

func (o *overlayFS) FileExists(path tspath.RootedFilePath) bool {
	if _, ok := o.overrides[o.CaseSensitivity().Canonicalize(path.AsString())]; ok {
		return true
	}
	return o.FS.FileExists(path)
}

func (o *overlayFS) ReadFile(path tspath.RootedFilePath) (string, bool) {
	if content, ok := o.overrides[o.CaseSensitivity().Canonicalize(path.AsString())]; ok {
		return content, true
	}
	return o.FS.ReadFile(path)
}
