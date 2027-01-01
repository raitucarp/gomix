package alias

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
)

// usedNames returns the package-level names the target package's own files
// refer to, tests in the package included, so the alias file can hold only
// those. The files are parsed, not type-checked: a name the package starts
// using is found while the code still fails to build for want of its alias.
//
// Only names no block of the code declares count; see freeNames. The aliased
// lookup finds the types the alias file can name, so a keyed literal of an
// aliased struct type is known to hold field names; nil knows no types.
func usedNames(dir, output, packageName string, aliased typeLookup) (map[string]bool, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	fileSet := token.NewFileSet()
	var files []*ast.File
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
		files = append(files, file)
	}
	walker := &freeNames{used: map[string]bool{}, packageTypes: packageTypes(files), aliased: aliased}
	for _, file := range files {
		walker.file(file)
	}
	return walker.used, nil
}

// packageTypes returns the type expression of each type declared at the
// package level of the files.
func packageTypes(files []*ast.File) map[string]ast.Expr {
	types := map[string]ast.Expr{}
	for _, file := range files {
		for _, declaration := range file.Decls {
			general, isGeneral := declaration.(*ast.GenDecl)
			if !isGeneral || general.Tok != token.TYPE {
				continue
			}
			for _, specification := range general.Specs {
				if typeSpecification, isType := specification.(*ast.TypeSpec); isType {
					types[typeSpecification.Name.Name] = typeSpecification.Type
				}
			}
		}
	}
	return types
}
