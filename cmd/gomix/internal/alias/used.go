package alias

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
)

// usedNames returns the identifiers the target package's own files refer to,
// tests in the package included, so the alias file can hold only those. The
// files are parsed, not type-checked: a name the package starts using is
// found while the code still fails to build for want of its alias.
//
// A selected name (value.Field, value.Method()) is a member, not a package
// name, so it never counts; neither do the names of struct fields,
// parameters and methods the package declares.
func usedNames(dir, output, packageName string) (map[string]bool, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	used := map[string]bool{}
	fileSet := token.NewFileSet()
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || name == output {
			continue
		}
		file, err := parser.ParseFile(fileSet, filepath.Join(dir, name), nil, parser.SkipObjectResolution)
		if err != nil {
			return nil, err
		}
		if file.Name.Name != packageName {
			continue // an external test package cannot see the aliases
		}
		ast.Inspect(file, func(node ast.Node) bool {
			return collect(node, used)
		})
	}
	return used, nil
}

// collect records an identifier and tells ast.Inspect whether to go on below
// the node, walking only the parts of members and declarations that can name
// an alias: the operand of a selector, the type of a field, and the receiver,
// signature and body of a function.
func collect(node ast.Node, used map[string]bool) bool {
	walk := func(part ast.Node) {
		ast.Inspect(part, func(inner ast.Node) bool { return collect(inner, used) })
	}
	switch node := node.(type) {
	case *ast.Ident:
		used[node.Name] = true
		return false
	case *ast.SelectorExpr:
		walk(node.X)
		return false
	case *ast.Field:
		if node.Type != nil {
			walk(node.Type)
		}
		return false
	case *ast.FuncDecl:
		if node.Recv != nil {
			walk(node.Recv)
		}
		walk(node.Type)
		if node.Body != nil {
			walk(node.Body)
		}
		return false
	}
	return true
}
