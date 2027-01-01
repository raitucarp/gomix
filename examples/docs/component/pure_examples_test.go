package component

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// plainHTMLPages show components that style plain HTML, so their examples
// need the elements themselves.
var plainHTMLPages = map[string]string{
	"prose.go": "Prose styles the plain HTML of an article",
}

// Examples are written with components alone: no element builders such
// as Div or P, no .Element() calls, and no lowercase helpers, so every
// name a reader sees in an example is a component they can use. Text
// nodes are fine.
func TestExamplesUsePureComponents(t *testing.T) {
	fileSet := token.NewFileSet()
	builders := elementBuilders(t, fileSet)
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	parsed := map[string]*ast.File{}
	helpers := map[string]bool{}
	for _, name := range files {
		if name == "alias.go" || strings.HasSuffix(name, "_test.go") || plainHTMLPages[name] != "" {
			continue
		}
		file, err := parser.ParseFile(fileSet, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		parsed[name] = file
		for _, declaration := range file.Decls {
			if function, isFunction := declaration.(*ast.FuncDecl); isFunction && function.Recv == nil && function.Name.Name != "init" && !ast.IsExported(function.Name.Name) {
				helpers[function.Name.Name] = true
			}
		}
	}
	var problems []string
	for name, file := range parsed {
		ast.Inspect(file, func(node ast.Node) bool {
			call, isCall := node.(*ast.CallExpr)
			if !isCall {
				return true
			}
			position := fileSet.Position(call.Pos())
			switch function := call.Fun.(type) {
			case *ast.Ident:
				if builders[function.Name] {
					problems = append(problems, position.String()+": element builder "+function.Name)
				}
				if helpers[function.Name] {
					problems = append(problems, position.String()+": lowercase helper "+function.Name)
				}
			case *ast.SelectorExpr:
				if function.Sel.Name == "Element" && len(call.Args) == 0 {
					problems = append(problems, position.String()+": .Element()")
				}
			}
			return true
		})
		_ = name
	}
	sort.Strings(problems)
	for _, problem := range problems {
		t.Error(problem)
	}
}

// attributeValueBuilders come from the element package but build the
// values a component's options take, such as an image's sources, not
// elements.
var attributeValueBuilders = []string{"Media", "Sources", "Sizes"}

// elementBuilders are the names alias.go gives the element package's
// builders, Text and the attribute value builders aside.
func elementBuilders(t *testing.T, fileSet *token.FileSet) map[string]bool {
	alias, err := parser.ParseFile(fileSet, "alias.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	fromElement := func(expression ast.Expr) bool {
		selector, isSelector := expression.(*ast.SelectorExpr)
		if !isSelector {
			return false
		}
		packageName, isName := selector.X.(*ast.Ident)
		return isName && packageName.Name == "element"
	}
	for _, declaration := range alias.Decls {
		switch declared := declaration.(type) {
		case *ast.GenDecl:
			for _, spec := range declared.Specs {
				if value, isValue := spec.(*ast.ValueSpec); isValue && len(value.Values) == 1 && fromElement(value.Values[0]) {
					names[value.Names[0].Name] = true
				}
			}
		case *ast.FuncDecl:
			ast.Inspect(declared.Body, func(node ast.Node) bool {
				if expression, isExpression := node.(ast.Expr); isExpression && fromElement(expression) {
					names[declared.Name.Name] = true
				}
				return true
			})
		}
	}
	delete(names, "Text")
	for _, value := range attributeValueBuilders {
		delete(names, value)
	}
	return names
}
