package shortcuts

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestShortcutsTakeValuesFromTheOptionsPackage checks that an option whose
// type another package declares gets a shortcut for each of that package's
// values, qualified and imported, but none for the standard library's.
func TestShortcutsTakeValuesFromTheOptionsPackage(t *testing.T) {
	directory := t.TempDir()
	write := func(name, content string) {
		path := filepath.Join(directory, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "module example.com/kit\n\ngo 1.25\n")
	write("palette/palette.go", `package palette

type Palette string

const (
	PaletteTeal Palette = "teal"
	PaletteBlue Palette = "blue"
)
`)
	write("badge/badge.go", `package badge

import (
	"time"

	"example.com/kit/palette"
)

type root struct{}

func (component *root) Palette(value palette.Palette) *root { return component }
func (component *root) Delay(value time.Duration) *root     { return component }
`)

	t.Chdir(directory)
	name, shortcuts, err := Find("badge", "shortcuts.go")
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, shortcut := range shortcuts {
		names = append(names, shortcut.Name)
	}
	if got, want := strings.Join(names, ","), "PaletteBlue,PaletteTeal"; got != want {
		t.Errorf("shortcuts = %s, want %s", got, want)
	}

	source, err := Render(name, shortcuts)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"example.com/kit/palette"`, "return component.Palette(palette.PaletteTeal)"} {
		if !strings.Contains(string(source), want) {
			t.Errorf("output lacks %s:\n%s", want, source)
		}
	}
}
