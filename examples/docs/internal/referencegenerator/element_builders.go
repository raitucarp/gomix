package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"sort"
	"strings"
)

// elementBuilder is one constructor of the element package: its name, the
// name a package's alias file gives it, and the arguments to call it with
// so it makes an element with nothing in it.
type elementBuilder struct {
	name      string
	alias     string
	arguments []string
}

// skippedConstructors make no element of their own kind: they wrap an
// element, a node or a phrase, or parse markup into an element another
// constructor also makes.
var skippedConstructors = map[string]bool{"Element": true, "CreateElementByNode": true, "SvgString": true, "Translation": true}

// loadElementBuilders reads the element package's constructors and the
// names aliasFile gives them, so the element pages can make each element
// and see which attribute each of its methods writes.
func loadElementBuilders(root string, aliasFile string) ([]elementBuilder, error) {
	fileSet := token.NewFileSet()
	paths, err := filepath.Glob(filepath.Join(root, "element", "*.go"))
	if err != nil {
		return nil, err
	}
	var builders []elementBuilder
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fileSet, path, nil, 0)
		if err != nil {
			return nil, err
		}
		for _, declaration := range file.Decls {
			function, isFunction := declaration.(*ast.FuncDecl)
			if !isFunction || function.Recv != nil || !function.Name.IsExported() || skippedConstructors[function.Name.Name] {
				continue
			}
			if function.Type.Results.NumFields() != 1 {
				continue
			}
			if _, isPointer := function.Type.Results.List[0].Type.(*ast.StarExpr); !isPointer {
				continue
			}
			builders = append(builders, elementBuilder{name: function.Name.Name, arguments: emptyArguments(function.Type.Params)})
		}
	}
	aliases, err := elementAliases(fileSet, aliasFile)
	if err != nil {
		return nil, err
	}
	var aliased []elementBuilder
	for _, builder := range builders {
		if alias, found := aliases[builder.name]; found {
			builder.alias = alias
			aliased = append(aliased, builder)
		}
	}
	sort.Slice(aliased, func(i, j int) bool { return aliased[i].name < aliased[j].name })
	return aliased, nil
}

// emptyArguments are the arguments that make an element with nothing in
// it: no children for a variadic parameter, an empty text for an element
// parameter, an empty string or zero otherwise.
func emptyArguments(parameters *ast.FieldList) []string {
	var arguments []string
	for _, field := range parameters.List {
		if _, isVariadic := field.Type.(*ast.Ellipsis); isVariadic {
			continue
		}
		argument := "nil"
		switch typed := field.Type.(type) {
		case *ast.Ident:
			switch typed.Name {
			case "string":
				argument = `""`
			case "int":
				argument = "0"
			case "IsElement":
				argument = `Text("")`
			}
		case *ast.StarExpr:
			if identifier, isIdentifier := typed.X.(*ast.Ident); isIdentifier && identifier.Name == "HtmlElement" {
				argument = `Text("")`
			}
		}
		count := len(field.Names)
		if count == 0 {
			count = 1
		}
		for range count {
			arguments = append(arguments, argument)
		}
	}
	return arguments
}

// elementAliases maps each function, type and constant of the element
// package to the name an alias file gives it.
func elementAliases(fileSet *token.FileSet, aliasFile string) (map[string]string, error) {
	file, err := parser.ParseFile(fileSet, aliasFile, nil, 0)
	if err != nil {
		return nil, err
	}
	aliases := map[string]string{}
	for _, declaration := range file.Decls {
		general, isGeneral := declaration.(*ast.GenDecl)
		if !isGeneral || (general.Tok != token.VAR && general.Tok != token.CONST) {
			continue
		}
		for _, spec := range general.Specs {
			value := spec.(*ast.ValueSpec)
			if len(value.Values) != 1 {
				continue
			}
			if selector, isSelector := value.Values[0].(*ast.SelectorExpr); isSelector {
				if qualifier, isIdentifier := selector.X.(*ast.Ident); isIdentifier && qualifier.Name == "element" {
					aliases[selector.Sel.Name] = value.Names[0].Name
				}
			}
		}
	}
	return aliases, nil
}

// emitElementBuilders renders the constructors as a Go source file.
func emitElementBuilders(builders []elementBuilder) string {
	var builder strings.Builder
	builder.WriteString(generatedHeader + "package markup\n\n")
	builder.WriteString("// elementBuilders make each element of the element package, empty, by\n// the name of its constructor.\n")
	builder.WriteString("var elementBuilders = map[string]func() any{\n")
	for _, constructor := range builders {
		fmt.Fprintf(&builder, "%s: func() any { return %s(%s) },\n", quote(constructor.name), constructor.alias, strings.Join(constructor.arguments, ", "))
	}
	builder.WriteString("}\n")
	return builder.String()
}
