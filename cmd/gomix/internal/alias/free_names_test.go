package alias

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path"
	"path/filepath"
	"slices"
	"testing"
)

// libraryTypes stands for the types of an aliased package: a struct, a
// struct defined through it, and a map keyed by constants.
const libraryTypes = `package library

type Props struct {
	Label string
}

type Options Props

type Tokens map[Token]string
`

// aliasedLibrary scans libraryTypes as if the alias file named each of its
// types without a prefix.
func aliasedLibrary(t *testing.T) typeLookup {
	file, err := parser.ParseFile(token.NewFileSet(), "library.go", libraryTypes, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	library := &pkgInfo{ImportPath: "example.com/library", Name: "library"}
	var symbols []*symbol
	for _, declaration := range file.Decls {
		for _, specification := range declaration.(*ast.GenDecl).Specs {
			typeSpecification := specification.(*ast.TypeSpec)
			name := typeSpecification.Name.Name
			symbols = append(symbols, &symbol{kind: kindType, name: name, alias: name, pkg: library, spec: typeSpecification})
		}
	}
	return aliasedTypes(symbols, nil)
}

// importedPackages stands for packages the target imports without aliasing
// them: shapes declares struct and map types, one defined through paint,
// whose files import it under another name.
var importedPackages = map[string]string{
	"example.com/shapes": `package shapes

import colors "example.com/paint"

type Box struct {
	Width int
	Fill  colors.Fill
}

type Frame = Box

type Panel colors.Swatch

type Boxes map[string]Box
`,
	"example.com/paint": `package paint

type Fill struct{ Shade int }

type Swatch struct{ Tone int }
`,
}

// importedLibrary writes importedPackages to disk, as go list would report
// them, and finds their types.
func importedLibrary(t *testing.T) *importedTypes {
	packages := map[string]*pkgInfo{}
	names := map[string]string{}
	for importPath, source := range importedPackages {
		name := path.Base(importPath)
		directory := filepath.Join(t.TempDir(), name)
		if err := os.MkdirAll(directory, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(directory, name+".go"), []byte(source), 0o644); err != nil {
			t.Fatal(err)
		}
		packages[importPath] = &pkgInfo{ImportPath: importPath, Name: name, Dir: directory, GoFiles: []string{name + ".go"}}
		names[importPath] = name
	}
	return newImportedTypes(packages, names)
}

// TestUsedNamesCountOnlyPackageLevelNames checks, source by source, that
// only names no block declares count as uses: field names in keyed struct
// literals, locals, parameters, type parameters, labels and interface
// methods do not, while keys of maps, arrays and literals of unknown type do.
func TestUsedNamesCountOnlyPackageLevelNames(t *testing.T) {
	for _, test := range []struct {
		name   string
		source string
		used   []string
		unused []string
	}{
		{
			name: "field names in a literal of a package struct",
			source: `type Link struct{ Created int }

var _ = Link{Created: Now()}
var _ = &Link{Created: 1}
`,
			used:   []string{"Link", "Now"},
			unused: []string{"Created"},
		},
		{
			name: "field names in a literal of an aliased struct",
			source: `var _ = Props{Label: Text()}
var _ = Options{Label: "defined through Props"}
`,
			used:   []string{"Props", "Options", "Text"},
			unused: []string{"Label"},
		},
		{
			name: "field names in literals without their type",
			source: `var _ = []Props{{Label: "a"}}
var _ = map[string]*Props{"b": {Label: "c"}}
var _ = [][]Props{{{Label: "d"}}}
`,
			used:   []string{"Props"},
			unused: []string{"Label"},
		},
		{
			name: "field names in literals of imported struct types",
			source: `import (
	"example.com/shapes"
	drawing "example.com/shapes"
)

var _ = shapes.Box{Width: Size, Fill: Paint()}
var _ = &drawing.Box{Width: 1}
var _ = []shapes.Box{{Width: 2}}
var _ = shapes.Frame{Width: 3}
var _ = shapes.Panel{Tone: 4}
var _ = shapes.Boxes{Primary: {Width: 5}}
`,
			used:   []string{"Size", "Paint", "Primary"},
			unused: []string{"Width", "Fill", "Tone", "Box", "Frame", "Panel", "Boxes"},
		},
		{
			name: "field names of struct type declarations",
			source: `type Link struct {
	Created Moment
	Problem
	Visits, Shares int
}
`,
			used:   []string{"Moment", "Problem"},
			unused: []string{"Created", "Visits", "Shares"},
		},
		{
			name: "keys of maps and arrays",
			source: `var _ = map[Key]string{Primary: "a"}
var _ = Tokens{Accent: "b"}
var _ = [...]string{First: "c"}
`,
			used: []string{"Key", "Primary", "Tokens", "Accent", "First"},
		},
		{
			name: "keys of a literal whose type is unknown",
			source: `import "net/http"

var _ = http.Header{Accept: nil}
var _ = Unknown{Field: 1}
`,
			used: []string{"Accept", "Unknown", "Field"},
		},
		{
			name: "parameters, locals and local types",
			source: `func Handle(Gap int) (Total int) {
	Width := Gap
	var Height = Width
	const Depth = 1
	for Index := range Count {
		Total += Index
	}
	switch Value := Any().(type) {
	case Number:
		Total += Value
	}
	type Row struct{ Name string }
	_ = Row{Name: Title}
	return Total + Height + Depth
}
`,
			used:   []string{"Count", "Any", "Number", "Title"},
			unused: []string{"Gap", "Total", "Width", "Height", "Depth", "Index", "Value", "Row", "Name"},
		},
		{
			name: "names used outside the block that declares them",
			source: `func Handle() {
	{
		Inner := 1
		_ = Inner
	}
	_ = Inner
	_ = Later
	var Later = 2
	_ = Later
}
`,
			used: []string{"Inner", "Later"},
		},
		{
			name: "selected names, labels and interface methods",
			source: `type Shape interface {
	Area() Unit
}

func Handle(shape Shape, value struct{ Created int }) {
Outer:
	for {
		_ = value.Created + shape.Area().Size
		break Outer
	}
}
`,
			used:   []string{"Shape", "Unit"},
			unused: []string{"Area", "Created", "Size", "Outer"},
		},
		{
			name: "type parameters",
			source: `func Map[Item Constraint](items []Item) []Item { return items }

type List[Element any] struct{ items []Element }

func (list *List[Element]) First() Element {
	var zero Element
	return zero
}
`,
			used:   []string{"Constraint", "List"},
			unused: []string{"Item", "Element"},
		},
		{
			name: "function literals and select clauses",
			source: `var _ = func(Size int, messages chan int) int {
	select {
	case Message := <-messages:
		return Message
	default:
	}
	return Size * Scale
}
`,
			used:   []string{"Scale"},
			unused: []string{"Size", "Message"},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			directory := t.TempDir()
			source := "package app\n\n" + test.source
			if err := os.WriteFile(filepath.Join(directory, "app.go"), []byte(source), 0o644); err != nil {
				t.Fatal(err)
			}
			used, err := usedNames(directory, "alias.go", "app", aliasedLibrary(t), importedLibrary(t))
			if err != nil {
				t.Fatal(err)
			}
			found := make([]string, 0, len(used))
			for name := range used {
				found = append(found, name)
			}
			slices.Sort(found)
			for _, name := range test.used {
				if !used[name] {
					t.Errorf("%s is used but was not found; found %v", name, found)
				}
			}
			for _, name := range test.unused {
				if used[name] {
					t.Errorf("%s counted as used; found %v", name, found)
				}
			}
		})
	}
}
