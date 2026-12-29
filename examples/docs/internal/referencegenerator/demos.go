package main

import (
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// skippedPackages hold no examples: the site's own vocabulary, the
// reference and the generators.
var skippedPackages = map[string]bool{"site": true, "reference": true, "internal": true}

type demo struct {
	name   string // the function's full name, as the runtime reports it
	source string
}

// loadDemos returns the body of every function of the docs pages that
// takes nothing and returns one value: every example a page can show.
func loadDemos(root string, module string) ([]demo, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	var demos []demo
	fileSet := token.NewFileSet()
	for _, entry := range entries {
		if !entry.IsDir() || skippedPackages[entry.Name()] || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		paths, err := filepath.Glob(filepath.Join(root, entry.Name(), "*.go"))
		if err != nil {
			return nil, err
		}
		for _, path := range paths {
			base := filepath.Base(path)
			if strings.HasSuffix(base, "_test.go") {
				continue
			}
			file, err := parser.ParseFile(fileSet, path, nil, parser.ParseComments)
			if err != nil {
				return nil, err
			}
			if ast.IsGenerated(file) {
				continue // aliases, galleries and these sources hold no examples
			}
			for _, declaration := range file.Decls {
				function, isFunction := declaration.(*ast.FuncDecl)
				if !isFunction || !isExample(function) {
					continue
				}
				demos = append(demos, demo{
					name:   module + "/" + entry.Name() + "." + function.Name.Name,
					source: functionBody(fileSet, function.Body),
				})
			}
		}
	}
	sort.Slice(demos, func(i, j int) bool { return demos[i].name < demos[j].name })
	return demos, nil
}

// isExample reports whether a function can be an example: a plain
// function with no parameters and one result.
func isExample(function *ast.FuncDecl) bool {
	return function.Recv == nil && function.Body != nil && function.Name.Name != "init" &&
		function.Type.Params.NumFields() == 0 &&
		function.Type.Results != nil && function.Type.Results.NumFields() == 1
}

// functionBody prints the statements of a function body, unindented. A
// body that is a single return statement shows only the returned
// expression.
func functionBody(fileSet *token.FileSet, block *ast.BlockStmt) string {
	if len(block.List) == 1 {
		if returned, isReturn := block.List[0].(*ast.ReturnStmt); isReturn && len(returned.Results) == 1 {
			var builder strings.Builder
			printer.Fprint(&builder, fileSet, returned.Results[0])
			return builder.String()
		}
	}
	var lines []string
	for _, statement := range block.List {
		var builder strings.Builder
		printer.Fprint(&builder, fileSet, statement)
		lines = append(lines, builder.String())
	}
	return strings.Join(lines, "\n")
}
