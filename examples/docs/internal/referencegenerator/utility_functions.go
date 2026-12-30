package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"sort"
	"strings"
)

// loadUtilityFunctions returns the names, as a package's alias file gives
// them, of the utilities of the styles package that take no argument, so
// the Styles pages can show the CSS each one writes.
func loadUtilityFunctions(root string, aliasFile string) ([]string, error) {
	fileSet := token.NewFileSet()
	packages, err := parser.ParseDir(fileSet, filepath.Join(root, "styles"), func(info fs.FileInfo) bool {
		return !strings.HasSuffix(info.Name(), "_test.go")
	}, 0)
	if err != nil {
		return nil, err
	}
	takesNothing := map[string]bool{}
	for _, styles := range packages {
		for _, file := range styles.Files {
			for _, declaration := range file.Decls {
				function, isFunction := declaration.(*ast.FuncDecl)
				if !isFunction || function.Recv != nil || !function.Name.IsExported() || function.Type.TypeParams != nil {
					continue
				}
				if function.Type.Params.NumFields() != 0 || function.Type.Results.NumFields() != 1 {
					continue
				}
				if result, isIdentifier := function.Type.Results.List[0].Type.(*ast.Ident); isIdentifier && result.Name == "ApplyProp" {
					takesNothing[function.Name.Name] = true
				}
			}
		}
	}
	aliases, err := parser.ParseFile(fileSet, aliasFile, nil, 0)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, declaration := range aliases.Decls {
		general, isGeneral := declaration.(*ast.GenDecl)
		if !isGeneral || general.Tok != token.VAR {
			continue
		}
		for _, spec := range general.Specs {
			value := spec.(*ast.ValueSpec)
			if len(value.Values) != 1 {
				continue
			}
			selector, isSelector := value.Values[0].(*ast.SelectorExpr)
			if !isSelector {
				continue
			}
			if qualifier, isIdentifier := selector.X.(*ast.Ident); isIdentifier && qualifier.Name == "styles" && takesNothing[selector.Sel.Name] {
				names = append(names, value.Names[0].Name)
			}
		}
	}
	sort.Strings(names)
	return names, nil
}

// emitUtilityFunctions renders the utilities as a Go source file.
func emitUtilityFunctions(names []string) string {
	var builder strings.Builder
	builder.WriteString(generatedHeader + "package utility\n\n")
	builder.WriteString("// utilityFunctions are the utilities that take no argument, by name.\n")
	builder.WriteString("var utilityFunctions = map[string]func() ApplyProp{\n")
	for _, name := range names {
		fmt.Fprintf(&builder, "%s: %s,\n", quote(name), name)
	}
	builder.WriteString("}\n")
	return builder.String()
}
