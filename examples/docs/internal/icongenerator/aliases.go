package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strconv"
)

// iconModule is the import path of the icon modules' parent.
const iconModule = "github.com/raitucarp/gomix/icons/"

// aliasNames maps each icon function, by import path and then by name, to
// the name the docs icon package's alias.go gives it. The names are
// usually the same (LuHouse); two sets that declare the same name get
// prefixed aliases (Font Awesome 5 and 6 both declare FaBrand500px).
type aliasNames map[string]map[string]string

// loadAliases reads the alias file of the docs icon package.
func loadAliases(path string) (aliasNames, error) {
	file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	imports := map[string]string{}
	for _, imported := range file.Imports {
		importPath, err := strconv.Unquote(imported.Path.Value)
		if err != nil {
			return nil, err
		}
		if imported.Name != nil {
			imports[imported.Name.Name] = importPath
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
			qualifier, isIdentifier := selector.X.(*ast.Ident)
			if !isIdentifier {
				continue
			}
			importPath := imports[qualifier.Name]
			if names[importPath] == nil {
				names[importPath] = map[string]string{}
			}
			names[importPath][selector.Sel.Name] = value.Names[0].Name
		}
	}
	return names, nil
}

// alias returns the alias of an icon function of set; ok is false when the
// alias file does not alias it.
func (names aliasNames) alias(set iconSet, function string) (alias string, ok bool) {
	alias, ok = names[iconModule+set.directory][function]
	return alias, ok
}
