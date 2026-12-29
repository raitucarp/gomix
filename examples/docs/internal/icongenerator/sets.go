package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// iconSet is one icon module: its directory under icons/, the Go names of
// its icon functions in alphabetical order, and how many bytes of markup
// its SVG files make on a page.
type iconSet struct {
	directory   string
	names       []string
	markupBytes int
}

// loadSets reads every icon module under directory.
func loadSets(directory string) ([]iconSet, error) {
	entries, err := os.ReadDir(directory)
	if err != nil {
		return nil, err
	}
	var sets []iconSet
	for _, entry := range entries {
		module := filepath.Join(directory, entry.Name())
		if !entry.IsDir() || !exists(filepath.Join(module, "go.mod")) {
			continue
		}
		names, err := iconFunctions(module)
		if err != nil {
			return nil, err
		}
		size, err := markupSize(module)
		if err != nil {
			return nil, err
		}
		sets = append(sets, iconSet{directory: entry.Name(), names: names, markupBytes: size})
	}
	return sets, nil
}

// iconFunctions returns the exported functions of the package in module
// that take nothing and return an icon (icons.IsIcon), sorted.
func iconFunctions(module string) ([]string, error) {
	paths, err := filepath.Glob(filepath.Join(module, "*.go"))
	if err != nil {
		return nil, err
	}
	fileSet := token.NewFileSet()
	var names []string
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fileSet, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return nil, err
		}
		for _, declaration := range file.Decls {
			function, isFunction := declaration.(*ast.FuncDecl)
			if isFunction && function.Recv == nil && function.Name.IsExported() && returnsIcon(function.Type) {
				names = append(names, function.Name.Name)
			}
		}
	}
	sort.Strings(names)
	return names, nil
}

// returnsIcon reports whether a function takes nothing and returns
// icons.IsIcon.
func returnsIcon(function *ast.FuncType) bool {
	if function.Params.NumFields() != 0 || function.Results.NumFields() != 1 {
		return false
	}
	selector, isSelector := function.Results.List[0].Type.(*ast.SelectorExpr)
	return isSelector && selector.Sel.Name == "IsIcon"
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
