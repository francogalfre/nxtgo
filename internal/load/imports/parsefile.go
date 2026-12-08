package imports

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
)

// parseFileWithoutOutsideBodies drops bodies outside the module, because type-checking them made net/http load slowly.
func parseFileWithoutOutsideBodies(moduleRoot string) func(*token.FileSet, string, []byte) (*ast.File, error) {
	return func(fileSet *token.FileSet, filename string, source []byte) (*ast.File, error) {
		if isInsideDirectory(moduleRoot, filename) {
			return parser.ParseFile(fileSet, filename, source, parser.AllErrors|parser.ParseComments)
		}

		file, err := parser.ParseFile(fileSet, filename, source, parser.SkipObjectResolution)
		if file != nil {
			stripFunctionBodies(file)
		}

		return file, err
	}
}

func stripFunctionBodies(file *ast.File) {
	for _, declaration := range file.Decls {
		if function, isFunction := declaration.(*ast.FuncDecl); isFunction {
			function.Body = nil
		}
	}
}

func isInsideDirectory(directory string, path string) bool {
	relative, err := filepath.Rel(directory, path)

	return err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(os.PathSeparator))
}
