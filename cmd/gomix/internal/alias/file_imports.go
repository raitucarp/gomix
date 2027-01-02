package alias

import (
	"go/ast"
	"path"
	"strings"
)

// fileImports maps the name each import of a file goes by to its import
// path. An import without a name goes by its package's name, which names
// finds by import path, or else by the last element of its path. Blank and
// dot imports name nothing a qualified name could use.
func fileImports(file *ast.File, names map[string]string) map[string]string {
	imports := map[string]string{}
	for _, specification := range file.Imports {
		importPath := strings.Trim(specification.Path.Value, "\"`")
		if specification.Name != nil {
			if name := specification.Name.Name; name != "_" && name != "." {
				imports[name] = importPath
			}
			continue
		}
		if name, known := names[importPath]; known {
			imports[name] = importPath
		} else {
			imports[path.Base(importPath)] = importPath
		}
	}
	return imports
}
