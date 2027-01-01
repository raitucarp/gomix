package utility

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"testing"
)

// TestUtilityReferenceNamesExist checks that every utility the reference
// lists is declared in this package, through its aliases, so the page
// cannot name a utility that does not exist.
func TestUtilityReferenceNamesExist(t *testing.T) {
	declared := packageDeclarations(t)
	for _, category := range utilityCategories {
		for _, family := range category.Families {
			for _, name := range family.Utilities {
				if !declared[name] {
					t.Errorf("%s, %s: %s is not declared", category.Group.Title, family.Property, name)
				}
			}
		}
	}
}

// packageDeclarations returns the names declared at the top level of this
// package's non-test files.
func packageDeclarations(t *testing.T) map[string]bool {
	t.Helper()
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	fileSet := token.NewFileSet()
	declared := map[string]bool{}
	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fileSet, name, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		for _, declaration := range file.Decls {
			switch typed := declaration.(type) {
			case *ast.FuncDecl:
				if typed.Recv == nil {
					declared[typed.Name.Name] = true
				}
			case *ast.GenDecl:
				for _, specification := range typed.Specs {
					switch specified := specification.(type) {
					case *ast.ValueSpec:
						for _, identifier := range specified.Names {
							declared[identifier.Name] = true
						}
					case *ast.TypeSpec:
						declared[specified.Name.Name] = true
					}
				}
			}
		}
	}
	return declared
}
