package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// font is one family of the google-fonts addon: its name as Google Fonts
// writes it, and the addon's functions that apply it as a style and load
// it into an app.
type font struct {
	family string
	style  string
	loader string
}

// fontKindType is the addon's type for a font family's constant.
const fontKindType = "googleFontKind"

// loadFonts reads the addon's sources: the family constants, the style
// functions that turn a constant into a font-family style, and the loader
// functions that build a font from a constant. Fonts are sorted by family,
// ignoring case.
func loadFonts(directory string) ([]font, error) {
	paths, err := filepath.Glob(filepath.Join(directory, "*.go"))
	if err != nil {
		return nil, err
	}
	families := map[string]string{}
	styles := map[string]string{}
	loaders := map[string]string{}
	fileSet := token.NewFileSet()
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fileSet, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return nil, err
		}
		for _, declaration := range file.Decls {
			switch declared := declaration.(type) {
			case *ast.GenDecl:
				if err := collectFamilies(declared, families); err != nil {
					return nil, err
				}
			case *ast.FuncDecl:
				if declared.Recv != nil || !declared.Name.IsExported() {
					continue
				}
				if constant, ok := styledConstant(declared); ok {
					styles[constant] = declared.Name.Name
				}
				if constant, ok := loadedConstant(declared); ok {
					loaders[constant] = declared.Name.Name
				}
			}
		}
	}
	var fonts []font
	for constant, family := range families {
		if styles[constant] == "" || loaders[constant] == "" {
			continue
		}
		fonts = append(fonts, font{family: family, style: styles[constant], loader: loaders[constant]})
	}
	sort.Slice(fonts, func(i, j int) bool {
		first, second := strings.ToLower(fonts[i].family), strings.ToLower(fonts[j].family)
		if first != second {
			return first < second
		}
		return fonts[i].family < fonts[j].family
	})
	return fonts, nil
}

// collectFamilies adds the family constants of a const block to families,
// by constant name.
func collectFamilies(declaration *ast.GenDecl, families map[string]string) error {
	if declaration.Tok != token.CONST {
		return nil
	}
	for _, specification := range declaration.Specs {
		value, isValue := specification.(*ast.ValueSpec)
		if !isValue || len(value.Names) != 1 || len(value.Values) != 1 {
			continue
		}
		typeName, isIdentifier := value.Type.(*ast.Ident)
		literal, isLiteral := value.Values[0].(*ast.BasicLit)
		if !isIdentifier || typeName.Name != fontKindType || !isLiteral {
			continue
		}
		family, err := strconv.Unquote(literal.Value)
		if err != nil {
			return err
		}
		families[value.Names[0].Name] = family
	}
	return nil
}

// styledConstant returns the family constant of a style function, written
// as `return constant.asFontFamily()`.
func styledConstant(function *ast.FuncDecl) (string, bool) {
	call, ok := returnedExpression(function).(*ast.CallExpr)
	if !ok {
		return "", false
	}
	selector, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || selector.Sel.Name != "asFontFamily" {
		return "", false
	}
	constant, ok := selector.X.(*ast.Ident)
	if !ok {
		return "", false
	}
	return constant.Name, true
}

// loadedConstant returns the family constant of a loader function, written
// as `return &googleFont{kind: constant}`.
func loadedConstant(function *ast.FuncDecl) (string, bool) {
	address, ok := returnedExpression(function).(*ast.UnaryExpr)
	if !ok || address.Op != token.AND {
		return "", false
	}
	composite, ok := address.X.(*ast.CompositeLit)
	if !ok {
		return "", false
	}
	for _, element := range composite.Elts {
		pair, isPair := element.(*ast.KeyValueExpr)
		if !isPair {
			continue
		}
		key, isKey := pair.Key.(*ast.Ident)
		constant, isConstant := pair.Value.(*ast.Ident)
		if isKey && isConstant && key.Name == "kind" {
			return constant.Name, true
		}
	}
	return "", false
}

// returnedExpression is the expression a one-statement function returns.
func returnedExpression(function *ast.FuncDecl) ast.Expr {
	if function.Body == nil || len(function.Body.List) != 1 {
		return nil
	}
	returned, ok := function.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(returned.Results) != 1 {
		return nil
	}
	return returned.Results[0]
}
