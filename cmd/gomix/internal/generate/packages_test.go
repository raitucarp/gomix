package generate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHasDirectivesFindsOnlyLinesStartingWithTheDirective(t *testing.T) {
	write := func(source string) string {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "doc.go"), []byte(source), 0o644); err != nil {
			t.Fatal(err)
		}
		return dir
	}
	cases := map[string]bool{
		"//go:generate go run ./gen\npackage p\n":                         true,
		"// Package p.\r\n//go:generate go run ./gen\r\npackage p\r\n":    true,
		"package p\n\nconst usage = `\n\t//go:generate go run ./gen\n`\n": false,
		"package p\n\n// see //go:generate lines elsewhere\n":             false,
	}
	for source, want := range cases {
		if found, err := hasDirectives(write(source)); err != nil || found != want {
			t.Errorf("hasDirectives(%q) = %v, %v; want %v", source, found, err, want)
		}
	}
}

func TestGomixOnlyTakesPackagesWithOnlyGomixDirectives(t *testing.T) {
	packageOf := func(files map[string]string, built ...string) *Package {
		dir := t.TempDir()
		for name, source := range files {
			if err := os.WriteFile(filepath.Join(dir, name), []byte(source), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		return &Package{Dir: dir, GoFiles: built}
	}
	const (
		aliasLine     = "//go:generate go run " + Tool + " alias -scope=element,styles -tidy=false\n"
		shortcutsLine = "//go:generate go run " + Tool + " shortcuts\n"
	)
	cases := []struct {
		name string
		pkg  *Package
		want int // directives returned, -1 for left to go generate
	}{
		{"alias then shortcuts", packageOf(map[string]string{"doc.go": aliasLine + shortcutsLine + "package p\n"}, "doc.go"), 2},
		{"another generator too", packageOf(map[string]string{"doc.go": aliasLine + "package p\n", "gen.go": "//go:generate go run ./gen\npackage p\n"}, "doc.go", "gen.go"), -1},
		{"a command it does not run", packageOf(map[string]string{"doc.go": "//go:generate go run " + Tool + " generate ./...\npackage p\n"}, "doc.go"), -1},
		{"a quoted argument", packageOf(map[string]string{"doc.go": "//go:generate go run " + Tool + " alias -include=\"addons/htmx\"\npackage p\n"}, "doc.go"), -1},
		{"an environment variable", packageOf(map[string]string{"doc.go": "//go:generate go run " + Tool + " alias -o $GOFILE.alias\npackage p\n"}, "doc.go"), -1},
		{"a test file", packageOf(map[string]string{"doc_test.go": aliasLine + "package p\n"}), -1},
		{"no directives", packageOf(map[string]string{"doc.go": "package p\n"}, "doc.go"), -1},
	}
	for _, c := range cases {
		directives, found, err := GomixOnly(c.pkg, "alias", "shortcuts")
		if err != nil {
			t.Fatal(err)
		}
		got := len(directives)
		if !found {
			got = -1
		}
		if got != c.want {
			t.Errorf("%s: got %d directives (found %v), want %d", c.name, len(directives), found, c.want)
		}
	}
}

func TestDirectivesKeepFileAndLineOrder(t *testing.T) {
	dir := t.TempDir()
	for name, source := range map[string]string{
		"b.go": "//go:generate third\npackage p\n",
		"a.go": "//go:generate first\n//go:generate second\npackage p\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(source), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	directives, err := Directives(&Package{Dir: dir})
	if err != nil {
		t.Fatal(err)
	}
	var words []string
	for _, d := range directives {
		words = append(words, d.Words...)
	}
	if strings.Join(words, " ") != "first second third" {
		t.Errorf("directives in order %v", words)
	}
}
