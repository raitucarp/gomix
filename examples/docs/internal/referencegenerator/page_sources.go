package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// pageSources are the Go files behind the site's pages: for each file
// that registers a page, that file and the files of its package that
// declare what it uses, such as its examples and embedded snippets.
//
// The site package's own pages, which it builds rather than registers,
// are named in sitePages; each shows its own file and the files named
// after it, such as landing_snippets.go, not the whole frame.
type pageSources struct {
	// pages maps a page's file to the files it shows, its own first.
	pages map[string][]string
	// files maps a file to its text.
	files map[string]string
}

// loadPageSources reads the page files of every package of the site,
// skipping the same packages as loadDemos.
func loadPageSources(root string) (pageSources, error) {
	sources := pageSources{pages: map[string][]string{}, files: map[string]string{}}
	entries, err := os.ReadDir(root)
	if err != nil {
		return sources, err
	}
	for _, entry := range entries {
		name := entry.Name()
		if !entry.IsDir() || (skippedPackages[name] && name != "site") || strings.HasPrefix(name, ".") {
			continue
		}
		if err := sources.addPackage(root, name); err != nil {
			return sources, err
		}
	}
	return sources, nil
}

// addPackage adds the page files of one package.
func (sources pageSources) addPackage(root string, packageName string) error {
	paths, err := filepath.Glob(filepath.Join(root, packageName, "*.go"))
	if err != nil {
		return err
	}
	fileSet := token.NewFileSet()
	parsed := map[string]*ast.File{}
	texts := map[string]string{}
	declaredIn := map[string]string{}
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		text, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		file, err := parser.ParseFile(fileSet, path, text, parser.ParseComments)
		if err != nil {
			return err
		}
		if ast.IsGenerated(file) {
			continue
		}
		name := packageName + "/" + filepath.Base(path)
		parsed[name] = file
		texts[name] = string(text)
		for _, declared := range topLevelNames(file) {
			declaredIn[declared] = name
		}
	}
	for name, file := range parsed {
		if !isPageFile(packageName, name, file) {
			continue
		}
		shown := map[string]bool{}
		ast.Inspect(file, func(node ast.Node) bool {
			if identifier, isIdentifier := node.(*ast.Ident); isIdentifier {
				if other, found := declaredIn[identifier.Name]; found && other != name && shows(packageName, name, other) {
					shown[other] = true
				}
			}
			return true
		})
		others := make([]string, 0, len(shown))
		for other := range shown {
			others = append(others, other)
		}
		sort.Strings(others)
		sources.pages[name] = append([]string{name}, others...)
		for _, file := range sources.pages[name] {
			sources.files[file] = texts[file]
		}
	}
	return nil
}

// sitePages are the files of the site package that make a page of their
// own.
var sitePages = map[string]bool{
	"site/landing.go":        true,
	"site/not_found.go":      true,
	"site/section_index.go":  true,
	"site/catalogue_page.go": true,
}

// isPageFile reports whether a file makes a page, or holds the examples
// that pages made by another file show, as the element examples do.
func isPageFile(packageName string, name string, file *ast.File) bool {
	if packageName == "site" {
		return sitePages[name]
	}
	return registersPage(file) || strings.HasPrefix(filepath.Base(name), "element_examples_")
}

// shows reports whether a page file's Code button shows another file of
// its package that declares something it uses.
func shows(packageName string, page string, other string) bool {
	if packageName != "site" {
		return true
	}
	stem := strings.TrimSuffix(page, ".go")
	return strings.HasPrefix(other, stem+"_")
}

// topLevelNames are the names a file declares at the top level.
func topLevelNames(file *ast.File) []string {
	var names []string
	for _, declaration := range file.Decls {
		switch declaration := declaration.(type) {
		case *ast.FuncDecl:
			if declaration.Recv == nil && declaration.Name.Name != "init" {
				names = append(names, declaration.Name.Name)
			}
		case *ast.GenDecl:
			for _, spec := range declaration.Specs {
				switch spec := spec.(type) {
				case *ast.ValueSpec:
					for _, name := range spec.Names {
						names = append(names, name.Name)
					}
				case *ast.TypeSpec:
					names = append(names, spec.Name.Name)
				}
			}
		}
	}
	return names
}

// registersPage reports whether a file calls Register or RegisterSubpage.
func registersPage(file *ast.File) bool {
	found := false
	ast.Inspect(file, func(node ast.Node) bool {
		if call, isCall := node.(*ast.CallExpr); isCall {
			if function, isIdentifier := call.Fun.(*ast.Ident); isIdentifier && (function.Name == "Register" || function.Name == "RegisterSubpage") {
				found = true
			}
		}
		return !found
	})
	return found
}

// emitPageSources renders the page sources as a Go source file.
func emitPageSources(sources pageSources) string {
	var builder strings.Builder
	builder.WriteString(generatedHeader + "package site\n\n")
	builder.WriteString("// pageSourceFiles maps each page's file to the files its Code button shows.\n")
	builder.WriteString("var pageSourceFiles = map[string][]string{\n")
	for _, page := range sortedKeys(sources.pages) {
		fmt.Fprintf(&builder, "%s: {", quote(page))
		for _, file := range sources.pages[page] {
			builder.WriteString(quote(file) + ", ")
		}
		builder.WriteString("},\n")
	}
	builder.WriteString("}\n\n// sourceFiles maps each of those files to its text.\n")
	builder.WriteString("var sourceFiles = map[string]string{\n")
	for _, file := range sortedKeys(sources.files) {
		fmt.Fprintf(&builder, "%s: %s,\n", quote(file), quote(sources.files[file]))
	}
	builder.WriteString("}\n")
	return builder.String()
}

// sortedKeys returns a map's keys in order.
func sortedKeys[Value any](entries map[string]Value) []string {
	keys := make([]string, 0, len(entries))
	for key := range entries {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
