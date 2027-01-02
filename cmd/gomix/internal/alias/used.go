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
// lookup finds the types the alias file can name, and imported the types of
// the packages the files import, so a keyed literal of an aliased or an
// imported struct type is known to hold field names; nil knows no types.
func usedNames(dir, output, packageName string, aliased typeLookup, imported *importedTypes) (map[string]bool, error) {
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
	var names map[string]string
	if imported != nil {
		names = imported.names
	}
	walker := &freeNames{used: map[string]bool{}, packageTypes: packageTypes(files, names), aliased: aliased, imported: imported, names: names}
	for _, file := range files {
		walker.file(file)
	}
	return walker.used, nil
}

// packageTypes returns the type expression of each type declared at the
// package level of the files, with the imports of the file declaring it.
// names holds the name of each package by import path.
func packageTypes(files []*ast.File, names map[string]string) map[string]importedType {
	types := map[string]importedType{}
	for _, file := range files {
		imports := fileImports(file, names)
		for _, declaration := range file.Decls {
			general, isGeneral := declaration.(*ast.GenDecl)
			if !isGeneral || general.Tok != token.TYPE {
				continue
			}
			for _, specification := range general.Specs {
				if typeSpecification, isType := specification.(*ast.TypeSpec); isType {
					types[typeSpecification.Name.Name] = importedType{expression: typeSpecification.Type, imports: imports}
				}
			}
		}
	}
	return types
}
