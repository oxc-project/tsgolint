package utils

import (
	"github.com/microsoft/TypeScript/tsc/shim/ast"
	"github.com/microsoft/TypeScript/tsc/shim/checker"
)

// GetConstantVariableInitializer returns the initializer of the variable referenced by node when
// eslint-utils' getStaticValue would follow it: the variable has a single declaration in the same
// file, binds a plain identifier, and is either const or never written after its initializer.
func GetConstantVariableInitializer(typeChecker *checker.Checker, node *ast.Node) *ast.Node {
	if !ast.IsIdentifier(node) {
		return nil
	}
	symbol := typeChecker.GetSymbolAtLocation(node)
	if symbol == nil || len(symbol.Declarations()) != 1 {
		return nil
	}
	declaration := symbol.Declarations()[0]
	if !ast.IsVariableDeclaration(declaration) || !ast.IsIdentifier(declaration.Name()) {
		return nil
	}
	initializer := declaration.Initializer()
	if initializer == nil {
		return nil
	}
	sourceFile := ast.GetSourceFileOfNode(declaration)
	if sourceFile != ast.GetSourceFileOfNode(node) {
		return nil
	}
	if ast.IsVarConst(declaration) || !hasWriteReference(typeChecker, sourceFile, symbol, declaration.Name().Text()) {
		return initializer
	}
	return nil
}

func hasWriteReference(typeChecker *checker.Checker, sourceFile *ast.SourceFile, symbol *ast.Symbol, name string) bool {
	var visit func(node *ast.Node) bool
	visit = func(node *ast.Node) bool {
		if ast.IsIdentifier(node) {
			if node.Text() != name || !ast.IsWriteAccess(node) {
				return false
			}
			if ast.IsShorthandPropertyAssignment(node.Parent) {
				return checker.Checker_GetShorthandAssignmentValueSymbol(typeChecker, node.Parent) == symbol
			}
			return typeChecker.GetSymbolAtLocation(node) == symbol
		}
		return node.ForEachChild(visit)
	}
	return sourceFile.AsNode().ForEachChild(visit)
}
