package gallery

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Every poster has its image file, and every favourite is a poster.
func TestPostersHaveFiles(t *testing.T) {
	for _, poster := range posters {
		if _, err := fs.Stat(public, strings.TrimPrefix(poster.Address(), "/")); err != nil {
			t.Errorf("%s: %v", poster.Slug, err)
		}
		if poster.Description == "" {
			t.Errorf("%s: no description for the alternative text", poster.Slug)
		}
	}
	for _, slug := range favourites {
		if _, found := posterNamed(slug); !found {
			t.Errorf("favourite %q is not a poster", slug)
		}
	}
}

// A static build writes the page and copies the posters beside it.
func TestStaticBuild(t *testing.T) {
	directory := t.TempDir()
	App(Static(directory), Web(Routes()...))

	page, err := os.ReadFile(filepath.Join(directory, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	markup := strings.ReplaceAll(string(page), `"`, "")
	for _, poster := range posters {
		for _, want := range []string{poster.Title, poster.Address(), "lightbox-" + poster.Slug} {
			if !strings.Contains(markup, want) {
				t.Errorf("page: want %q", want)
			}
		}
		if _, err := os.Stat(filepath.Join(directory, "public", "posters", poster.Slug+".svg")); err != nil {
			t.Error(err)
		}
	}
	if !strings.Contains(markup, "Favourite posters") {
		t.Error("page: want the carousel's label")
	}
}
