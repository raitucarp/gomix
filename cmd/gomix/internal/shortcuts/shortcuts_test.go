package shortcuts

import (
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestShortcutsCoverEveryValueOfEveryOption(t *testing.T) {
	directory := t.TempDir()
	write := func(name, content string) {
		if err := os.WriteFile(filepath.Join(directory, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "module example\n\ngo 1.25\n")
	write("badge.go", `package badge

type Variant string

const (
	Solid   Variant = "solid"
	Outline Variant = "outline"
)

type Size string

const (
	// AnotherSize comes first but is only another name for SizeSm.
	AnotherSize Size = "sm"
	SizeSm Size = "sm"
	SizeMd Size = "md"
	// SizeMedium is the long name of SizeMd.
	SizeMedium = SizeMd
	// DefaultSize is another name for a value, and gets no shortcut.
	DefaultSize = SizeMd
)

// ButtonType names its values after itself, so Type gets TypeSubmit.
type ButtonType string

const (
	ButtonTypeSubmit ButtonType = "submit"
	ButtonTypeReset  ButtonType = "reset"
)

type root struct {
	variant    Variant
	size       Size
	buttonType ButtonType
}

func New() *root { return &root{} }

func (component *root) Variant(variant Variant) *root { component.variant = variant; return component }
func (component *root) Size(size Size) *root          { component.size = size; return component }
func (component *root) Label(text string) *root       { return component }
func (component *root) Type(kind ButtonType) *root    { component.buttonType = kind; return component }

// Kind has too many values to name, so it has no shortcuts.
//
//gomix:noshortcuts
func (component *root) Kind(kind ButtonType) *root { return component }
func (component *root) VariantSolid() *root           { return component.Variant(Solid) }
`)
	write("shortcuts.go", "package badge\n\nthis file is stale and ignored\n")

	t.Chdir(directory)
	name, shortcuts, err := Find(".", "shortcuts.go")
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, shortcut := range shortcuts {
		names = append(names, shortcut.Name)
	}
	got := strings.Join(names, ",")
	want := "SizeSm,SizeMd,SizeMedium,TypeSubmit,TypeReset,VariantOutline"
	if got != want {
		t.Errorf("shortcuts = %s, want %s (VariantSolid is declared by hand)", got, want)
	}

	source, err := Render(name, shortcuts)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(source), "func (component *root) SizeMedium() *root { return component.Size(SizeMedium) }") {
		t.Errorf("unexpected output:\n%s", source)
	}
	if !strings.Contains(string(source), "func (component *root) TypeSubmit() *root { return component.Type(ButtonTypeSubmit) }") {
		t.Errorf("a value named after its type is not named after the option:\n%s", source)
	}
}

// TestShortcutNamedAfterOptionNeedsWholeWord checks that a constant only
// counts as named after an option when the option is a whole word of it:
// Aside is a value of As, so its shortcut is AsAside, not Aside.
func TestShortcutNamedAfterOptionNeedsWholeWord(t *testing.T) {
	directory := t.TempDir()
	write := func(name, content string) {
		if err := os.WriteFile(filepath.Join(directory, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "module example\n\ngo 1.25\n")
	write("box.go", `package box

type Tag string

const (
	Aside   Tag = "aside"
	Section Tag = "section"
	// AsideTag is another name for Aside.
	AsideTag = Aside
	Level1 Tag = "h1"
)

type root struct{ tag Tag }

func New() *root { return &root{} }

func (component *root) As(tag Tag) *root { component.tag = tag; return component }
`)
	t.Chdir(directory)
	_, shortcuts, err := Find(".", "shortcuts.go")
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, shortcut := range shortcuts {
		names = append(names, shortcut.Name)
	}
	if got, want := strings.Join(names, ","), "AsAside,AsSection,AsLevel1"; got != want {
		t.Errorf("shortcuts = %s, want %s", got, want)
	}
}

func TestValueNameLeavesOutTheWordsOfItsType(t *testing.T) {
	for constant, want := range map[string]string{
		"ButtonTypeSubmit":       "Submit",
		"InputAutoCompleteEmail": "Email",
		"DateInputType":          "Date",
		"Level1":                 "Level1",
		"Solid":                  "Solid",
		"InputType":              "InputType",
	} {
		typeName := map[string]string{"ButtonTypeSubmit": "ButtonType", "InputAutoCompleteEmail": "InputAutoCompleteValue", "DateInputType": "InputType", "Level1": "Level", "Solid": "Variant", "InputType": "InputType"}[constant]
		parameter := types.NewNamed(types.NewTypeName(token.NoPos, nil, typeName, nil), types.Typ[types.String], nil)
		if got := valueName(constant, parameter); got != want {
			t.Errorf("valueName(%s, %s) = %s, want %s", constant, typeName, got, want)
		}
	}
}

func TestNamedAfter(t *testing.T) {
	for _, c := range []struct {
		constant, option string
		want             bool
	}{
		{"SizeMd", "Size", true},
		{"Size2xl", "Size", true},
		{"Aside", "As", false},
		{"Sizeable", "Size", false},
		{"Size", "Size", true},
	} {
		if got := namedAfter(c.constant, c.option); got != c.want {
			t.Errorf("namedAfter(%q, %q) = %v, want %v", c.constant, c.option, got, c.want)
		}
	}
}
