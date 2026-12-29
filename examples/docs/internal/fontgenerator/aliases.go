package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strconv"
)

// addonPath is the import path of the google-fonts addon.
const addonPath = "github.com/raitucarp/gomix/addons/google-fonts"

// aliasNames maps each function of the addon to the name the docs addon
// package's alias.go gives it, which is the name an app writes:
// googlefonts.FontAbel is aliased GoogleFontAbel.
type aliasNames map[string]string

// loadAliases reads the alias file of the docs addon package.
func loadAliases(path string) (aliasNames, error) {
	file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	qualifier := ""
	for _, imported := range file.Imports {
		importPath, err := strconv.Unquote(imported.Path.Value)
		if err != nil {
			return nil, err
		}
		if importPath == addonPath && imported.Name != nil {
			qualifier = imported.Name.Name
		}
	}
	names := aliasNames{}
	for _, declaration := range file.Decls {
		general, isGeneral := declaration.(*ast.GenDecl)
		if !isGeneral || general.Tok != token.VAR {
			continue
		}
		for _, specification := range general.Specs {
			value, isValue := specification.(*ast.ValueSpec)
			if !isValue || len(value.Names) != 1 || len(value.Values) != 1 {
				continue
			}
			selector, isSelector := value.Values[0].(*ast.SelectorExpr)
			if !isSelector {
				continue
			}
			if source, isIdentifier := selector.X.(*ast.Ident); isIdentifier && source.Name == qualifier {
				names[selector.Sel.Name] = value.Names[0].Name
			}
		}
	}
	return names, nil
}
