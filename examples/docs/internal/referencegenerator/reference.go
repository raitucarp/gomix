package main

import (
	"go/ast"
	"go/doc"
	"go/parser"
	"go/printer"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// modulePath is the import path of the repository root.
const modulePath = "github.com/raitucarp/gomix"

// skippedDirectories are directory names whose packages are not public API.
// Hidden directories are skipped too.
var skippedDirectories = map[string]bool{
	"examples": true, "internal": true,
	"testdata": true, "tmp": true, "dist": true, "node_modules": true,
}

// loadReference documents every public package under root, except icon
// sets (thousands of generated constructors) and commands.
func loadReference(root string) ([]referencePackage, error) {
	var packages []referencePackage
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || !entry.IsDir() {
			return err
		}
		relative, _ := filepath.Rel(root, path)
		relative = filepath.ToSlash(relative)
		if relative == "." {
			relative = ""
		}
		if skippedDirectories[entry.Name()] || (relative != "" && strings.HasPrefix(entry.Name(), ".")) || strings.HasPrefix(relative, "cmd") ||
			(strings.HasPrefix(relative, "icons/") && relative != "icons") {
			return filepath.SkipDir
		}
		documented, found, err := loadPackage(path, relative)
		if found {
			packages = append(packages, documented)
		}
		return err
	})
	sort.Slice(packages, func(i, j int) bool { return packages[i].path < packages[j].path })
	return packages, err
}

// loadPackage documents the package in directory, if it has one that is
// not a command.
func loadPackage(directory string, relative string) (referencePackage, bool, error) {
	entries, err := os.ReadDir(directory)
	if err != nil {
		return referencePackage{}, false, err
	}
	fileSet := token.NewFileSet()
	var files []*ast.File
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fileSet, filepath.Join(directory, name), nil, parser.ParseComments)
		if err != nil {
			return referencePackage{}, false, err
		}
		if isGenerated(file) {
			continue // aliases are documented where they point
		}
		files = append(files, file)
	}
	if len(files) == 0 || files[0].Name.Name == "main" {
		return referencePackage{}, false, nil
	}

	importPath := modulePath
	if relative != "" {
		importPath += "/" + relative
	}
	// All declarations are read so that the options of unexported component
	// types (accordion's root, item, ...) are documented; unexported
	// functions, values and methods are then left out.
	documented, err := doc.NewFromFiles(fileSet, files, importPath, doc.AllDecls)
	if err != nil {
		return referencePackage{}, false, err
	}

	result := referencePackage{
		path:          relative,
		name:          documented.Name,
		synopsis:      documented.Synopsis(documented.Doc),
		documentation: commentBlocks(documented, documented.Doc),
	}
	// placed records where a declaration is, for its source link.
	placed := func(node ast.Node, item referenceItem) referenceItem {
		position := fileSet.Position(node.Pos())
		item.file = filepath.Base(position.Filename)
		item.line = position.Line
		return item
	}
	values := func(list []*doc.Value) []referenceItem {
		var items []referenceItem
		for _, value := range list {
			if !anyExported(value.Names) {
				continue
			}
			items = append(items, placed(value.Decl, referenceItem{
				kind:          value.Decl.Tok.String(),
				name:          strings.Join(value.Names, ", "),
				declaration:   source(fileSet, value.Decl),
				documentation: commentBlocks(documented, value.Doc),
			}))
		}
		return items
	}
	functions := func(list []*doc.Func, kind string, receiver string) []referenceItem {
		var items []referenceItem
		for _, function := range list {
			if !ast.IsExported(function.Name) {
				continue
			}
			name := function.Name
			if receiver != "" {
				name = receiver + "." + name
			}
			items = append(items, placed(function.Decl, functionItem(fileSet, documented, function, kind, name)))
		}
		return items
	}
	result.constants = values(documented.Consts)
	result.variables = values(documented.Vars)
	result.functions = functions(documented.Funcs, "func", "")
	for _, typ := range documented.Types {
		if !ast.IsExported(typ.Name) && !hasExportedMethod(typ) {
			continue
		}
		hideUnexportedFields(typ.Decl)
		declaration := source(fileSet, typ.Decl)
		if !ast.IsExported(typ.Name) {
			declaration = "type " + typ.Name // its fields are not API
		}
		result.types = append(result.types, referenceType{
			item: placed(typ.Decl, referenceItem{
				kind:          "type",
				name:          typ.Name,
				declaration:   declaration,
				documentation: commentBlocks(documented, typ.Doc),
			}),
			constants:    values(typ.Consts),
			variables:    values(typ.Vars),
			constructors: functions(typ.Funcs, "func", ""),
			methods:      functions(typ.Methods, "method", typ.Name),
		})
	}
	return result, true, nil
}

func functionItem(fileSet *token.FileSet, documented *doc.Package, function *doc.Func, kind string, name string) referenceItem {
	declaration := *function.Decl
	declaration.Body = nil
	declaration.Doc = nil
	return referenceItem{
		kind:          kind,
		name:          name,
		declaration:   source(fileSet, &declaration),
		documentation: commentBlocks(documented, function.Doc),
	}
}

// declarationPrinter prints declarations as gofmt does: tabs indent, and
// spaces align the columns of a block of constants or fields, so they line
// up whatever width a page gives a tab.
var declarationPrinter = printer.Config{Mode: printer.UseSpaces | printer.TabIndent, Tabwidth: 8}

// source prints a declaration without its comments.
func source(fileSet *token.FileSet, node ast.Node) string {
	if general, isGeneral := node.(*ast.GenDecl); isGeneral {
		copied := *general
		copied.Doc = nil
		node = &copied
	}
	var builder strings.Builder
	declarationPrinter.Fprint(&builder, fileSet, node)
	return builder.String()
}

// generatedHeaders start the generated files that are not a package's API:
// a package's aliases re-export other packages.
var generatedHeaders = []string{
	"// Code generated by gomix alias. DO NOT EDIT.",
}

// isGenerated reports whether a file was written by gomix alias.
func isGenerated(file *ast.File) bool {
	if len(file.Comments) == 0 || file.Comments[0].Pos() > file.Package {
		return false
	}
	first := file.Comments[0].List[0].Text
	for _, header := range generatedHeaders {
		if first == header {
			return true
		}
	}
	return false
}

func anyExported(names []string) bool {
	for _, name := range names {
		if ast.IsExported(name) {
			return true
		}
	}
	return false
}

func hasExportedMethod(typ *doc.Type) bool {
	for _, method := range typ.Methods {
		if ast.IsExported(method.Name) {
			return true
		}
	}
	return false
}

// hideUnexportedFields drops the unexported fields of a struct declaration,
// which are not API, as go doc does.
func hideUnexportedFields(declaration *ast.GenDecl) {
	for _, spec := range declaration.Specs {
		typeSpec, isType := spec.(*ast.TypeSpec)
		if !isType {
			continue
		}
		structure, isStruct := typeSpec.Type.(*ast.StructType)
		if !isStruct {
			continue
		}
		var kept []*ast.Field
		for _, field := range structure.Fields.List {
			if fieldIsExported(field) {
				kept = append(kept, field)
			}
		}
		structure.Fields.List = kept
	}
}

func fieldIsExported(field *ast.Field) bool {
	if len(field.Names) == 0 { // embedded: exported if its type name is
		typ := field.Type
		if star, isPointer := typ.(*ast.StarExpr); isPointer {
			typ = star.X
		}
		switch name := typ.(type) {
		case *ast.Ident:
			return name.IsExported()
		case *ast.SelectorExpr:
			return name.Sel.IsExported()
		}
		return false
	}
	for _, name := range field.Names {
		if name.IsExported() {
			return true
		}
	}
	return false
}
