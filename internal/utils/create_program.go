package utils

import (
	"context"
	"fmt"
	"strings"

	"github.com/microsoft/TypeScript/tsc/shim/compiler"
	"github.com/microsoft/TypeScript/tsc/shim/core"
	"github.com/microsoft/TypeScript/tsc/shim/tsoptions"
	"github.com/microsoft/TypeScript/tsc/shim/tspath"
	"github.com/microsoft/TypeScript/tsc/shim/vfs"
	"github.com/typescript-eslint/tsgolint/internal/diagnostic"
)

func enhanceHelpDiagnosticMessage(msg string) string {
	if strings.Contains(msg, "Please remove it from your configuration.") {
		return msg + "\n" + "See https://github.com/oxc-project/tsgolint/issues/351 for more information."

	}
	return msg
}

func CreateProgram(singleThreaded bool, fs vfs.FS, cwd string, tsconfigPath string, host compiler.CompilerHost, suppressProgramDiagnostics bool) (*compiler.Program, []diagnostic.Internal, error) {
	resolvedConfigPath := tspath.ToRootedFilePath(tsconfigPath, tspath.RootedDirectoryPathFromAbsolute(cwd))
	if !fs.FileExists(resolvedConfigPath) {
		return nil, nil, fmt.Errorf("couldn't read tsconfig at %v", resolvedConfigPath)
	}

	configParseResult, diagnostics := tsoptions.GetParsedCommandLineOfConfigFile(resolvedConfigPath, &core.CompilerOptions{NoEmit: core.TSTrue}, nil, tsoptions.NewDefaultParseConfigHost(host.FS()), nil)

	if len(diagnostics) > 0 {
		internalDiags := make([]diagnostic.Internal, len(diagnostics))
		for i, d := range diagnostics {
			loc := d.Loc()
			filePath := resolvedConfigPath.AsString()
			if d.File() != nil && d.File().FileName() != "" {
				filePath = d.File().FileName().AsString()
			}
			internalDiags[i] = diagnostic.Internal{
				Range:       core.NewTextRange(loc.Pos(), loc.End()),
				Id:          "tsconfig-error",
				Description: "Invalid tsconfig",
				Help:        GetDiagnosticMessage(d),
				FilePath:    &filePath,
			}
		}
		return nil, internalDiags, nil
	}

	if len(configParseResult.Errors) > 0 && !suppressProgramDiagnostics {
		internalDiags := make([]diagnostic.Internal, len(configParseResult.Errors))
		for i, e := range configParseResult.Errors {
			loc := e.Loc()
			filePath := resolvedConfigPath.AsString()
			if e.File() != nil && e.File().FileName() != "" {
				filePath = e.File().FileName().AsString()
			}
			internalDiags[i] = diagnostic.Internal{
				Range:       core.NewTextRange(loc.Pos(), loc.End()),
				Id:          "tsconfig-error",
				Description: "Invalid tsconfig",
				Help:        GetDiagnosticMessage(e),
				FilePath:    &filePath,
			}
		}
		return nil, internalDiags, nil
	}

	opts := compiler.ProgramOptions{
		Config:                      configParseResult,
		SingleThreaded:              core.TSTrue,
		Host:                        host,
		UseSourceOfProjectReference: true,
		// TODO: custom checker pool
		// CreateCheckerPool: func(p *compiler.Program) compiler.CheckerPool {},
	}
	if !singleThreaded {
		opts.SingleThreaded = core.TSFalse
	}
	program, err := compiler.NewProgram(context.Background(), opts)
	if err != nil {
		return nil, nil, err
	}

	program_diagnostics := program.GetProgramDiagnostics()
	if len(program_diagnostics) > 0 && !suppressProgramDiagnostics {
		// Convert ast.Diagnostic to diagnostic.Internal
		internalDiags := make([]diagnostic.Internal, len(program_diagnostics))
		for i, d := range program_diagnostics {
			loc := d.Loc()
			filePath := resolvedConfigPath.AsString()
			if d.File() != nil && d.File().FileName() != "" {
				filePath = d.File().FileName().AsString()
			}
			internalDiags[i] = diagnostic.Internal{
				Range:       core.NewTextRange(loc.Pos(), loc.End()),
				Id:          "tsconfig-error",
				Description: "Invalid tsconfig",
				Help:        enhanceHelpDiagnosticMessage(GetDiagnosticMessage(d)),
				FilePath:    &filePath,
			}
		}
		return nil, internalDiags, nil
	}

	// TODO: report syntactic diagnostics?

	program.BindSourceFiles()

	return program, nil, nil
}

func CreateInferredProjectProgram(singleThreaded bool, fs vfs.FS, cwd string, host compiler.CompilerHost, fileNames []string) (*compiler.Program, []diagnostic.Internal, error) {
	directory := tspath.RootedDirectoryPathFromAbsolute(cwd)
	opts := compiler.ProgramOptions{
		Config: tsoptions.NewParsedCommandLine(&core.CompilerOptions{
			AllowJs:                    core.TSTrue,
			Module:                     core.ModuleKindESNext,
			ModuleResolution:           core.ModuleResolutionKindBundler,
			Target:                     core.ScriptTargetES2022,
			Jsx:                        core.JsxEmitReactJSX,
			AllowImportingTsExtensions: core.TSTrue,
			StrictNullChecks:           core.TSTrue,
			StrictFunctionTypes:        core.TSTrue,
			SourceMap:                  core.TSTrue,
			ESModuleInterop:            core.TSTrue,
			AllowNonTsExtensions:       core.TSTrue,
			ResolveJsonModule:          core.TSTrue,
			NoEmit:                     core.TSTrue,
		}, Map(fileNames, directory.ResolveFile), nil, directory, fs.CaseSensitivity()),
		SingleThreaded: core.TSTrue,
		Host:           host,
	}
	if !singleThreaded {
		opts.SingleThreaded = core.TSFalse
	}
	program, err := compiler.NewProgram(context.Background(), opts)
	if err != nil {
		return nil, nil, err
	}

	// TODO: report syntactic diagnostics?

	program.BindSourceFiles()
	return program, nil, nil
}
