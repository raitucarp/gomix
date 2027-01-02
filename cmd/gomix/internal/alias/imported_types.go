package alias

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
)

// importedTypes finds the types of the packages go list reported, parsing a
// package's files the first time one of its types is looked up, so a
// literal of a type from another package, such as http.Server{Addr: ...},
// is known to hold field names. A nil importedTypes knows no types.
type importedTypes struct {
	// packages holds what go list reported of each package, by import path.
	packages map[string]*pkgInfo
	// names holds the name of each package, by import path.
	names map[string]string
	// parsed holds the types each parsed package declares, by name.
	parsed map[string]map[string]importedType
}

// importedType is a type declared at the package level of another package:
// its type expression, and the imports of the file that declares it.
type importedType struct {
	expression ast.Expr
	imports    map[string]string
}

func newImportedTypes(packages map[string]*pkgInfo, names map[string]string) *importedTypes {
	return &importedTypes{packages: packages, names: names, parsed: map[string]map[string]importedType{}}
}

// find returns the type expression of the package-level type name declares
// in the package at importPath, with the lookup for the names inside it.
func (types *importedTypes) find(importPath, name string) (ast.Expr, typeLookup) {
	if types == nil {
		return nil, nil
	}
	declared, found := types.load(importPath)[name]
	if !found {
		return nil, nil
	}
	return declared.expression, types.lookupIn(importPath, declared.imports)
}

// lookupIn resolves the names inside a type declared in the package at
// importPath, in a file with those imports.
func (types *importedTypes) lookupIn(importPath string, imports map[string]string) typeLookup {
	return func(qualifier, name string) (ast.Expr, typeLookup) {
		if qualifier == "" {
			return types.find(importPath, name)
		}
		if importedPath, imported := imports[qualifier]; imported {
			return types.find(importedPath, name)
		}
		return nil, nil
	}
}

// load parses the files of the package at importPath once and returns its
// package-level types. A package go list did not report, or whose files do
// not parse, declares none.
func (types *importedTypes) load(importPath string) map[string]importedType {
	if declared, parsed := types.parsed[importPath]; parsed {
		return declared
	}
	declared := map[string]importedType{}
	types.parsed[importPath] = declared
	listed := types.packages[importPath]
	if listed == nil {
		return declared
	}
	fileSet := token.NewFileSet()
	for _, name := range listed.GoFiles {
		file, err := parser.ParseFile(fileSet, filepath.Join(listed.Dir, name), nil, parser.SkipObjectResolution)
		if err != nil {
			continue
		}
		imports := fileImports(file, types.names)
		for _, declaration := range file.Decls {
			general, isGeneral := declaration.(*ast.GenDecl)
			if !isGeneral || general.Tok != token.TYPE {
				continue
			}
			for _, specification := range general.Specs {
				typeSpecification := specification.(*ast.TypeSpec)
				declared[typeSpecification.Name.Name] = importedType{expression: typeSpecification.Type, imports: imports}
			}
		}
	}
	return declared
}
