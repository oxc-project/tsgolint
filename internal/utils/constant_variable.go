package utils

import (
	"github.com/microsoft/TypeScript/tsc/shim/ast"
	"github.com/microsoft/TypeScript/tsc/shim/checker"
)

// GetVariableSymbol resolves the variable in a reference like { x }, where x also names a property.
func GetVariableSymbol(typeChecker *checker.Checker, id *ast.Node) *ast.Symbol {
	parent := id.Parent
	if ast.IsShorthandPropertyAssignment(parent) && parent.Name() == id {
		return typeChecker.GetShorthandAssignmentValueSymbol(parent)
	}
	return typeChecker.GetSymbolAtLocation(id)
}

// GetConstantVariableInitializer returns the initializer of the variable referenced by node when
// eslint-utils' getStaticValue would follow it: the variable has a single declaration in the same
// file, binds a plain identifier, and is either const or never written after its initializer.
func GetConstantVariableInitializer(typeChecker *checker.Checker, node *ast.Node) *ast.Node {
	if !ast.IsIdentifier(node) {
		return nil
	}
	symbol := typeChecker.GetSymbolAtLocation(node)
	sourceFile := ast.GetSourceFileOfNode(node)
	declaration := GetVariableDeclaration(symbol, sourceFile)
	if declaration == nil {
		return nil
	}
	if ast.IsVarConst(declaration) || !hasWriteReference(typeChecker, sourceFile, symbol, declaration.Name().Text()) {
		return declaration.Initializer()
	}
	return nil
}

// GetVariableDeclaration only follows plain bindings in the file being analyzed.
func GetVariableDeclaration(symbol *ast.Symbol, sourceFile *ast.SourceFile) *ast.Node {
	if symbol == nil || len(symbol.Declarations()) != 1 {
		return nil
	}
	declaration := symbol.Declarations()[0]
	if !ast.IsVariableDeclaration(declaration) || !ast.IsIdentifier(declaration.Name()) ||
		declaration.Initializer() == nil || ast.GetSourceFileOfNode(declaration) != sourceFile {
		return nil
	}
	return declaration
}

func hasWriteReference(typeChecker *checker.Checker, sourceFile *ast.SourceFile, symbol *ast.Symbol, name string) bool {
	var visit func(node *ast.Node) bool
	visit = func(node *ast.Node) bool {
		if ast.IsIdentifier(node) {
			if node.Text() != name || !ast.IsWriteAccess(node) {
				return false
			}
			return GetVariableSymbol(typeChecker, node) == symbol
		}
		return node.ForEachChild(visit)
	}
	return sourceFile.AsNode().ForEachChild(visit)
}
