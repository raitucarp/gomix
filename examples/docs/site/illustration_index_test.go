package site

import "testing"

// Every page finds a picture: its own, or its nearest parent's.
func TestIllustrationOfBorrowsFromTheParent(t *testing.T) {
	if len(illustrations.Tiles) == 0 {
		t.Fatal("public/illustrations/index.json has no tiles")
	}
	reference, found := illustrationOf("/reference/")
	if !found {
		t.Fatal("the reference page has no picture")
	}
	own, found := illustrationOf("/reference/gomix/element")
	if !found || own == reference {
		t.Fatalf("a package page shows %v, want a picture of its own", own)
	}
	borrowed, found := illustrationOf("/reference/gomix/element/no-such-page")
	if !found || borrowed != own {
		t.Errorf("a page below a package shows %v, want the package's picture %v", borrowed, own)
	}
	if _, found := illustrationOf("/"); !found {
		t.Error("the home page has no picture")
	}
	if _, found := illustrationOf("/no-such-section/page"); found {
		t.Error("a page outside every section found a picture")
	}
}

// Every tile names a sheet the site serves.
func TestIllustrationSheetsExist(t *testing.T) {
	for path, tile := range illustrations.Tiles {
		if _, err := public.ReadFile("public/" + illustrationsFolder + "/" + tile.Sheet + ".webp"); err != nil {
			t.Errorf("%s: sheet %s is missing", path, tile.Sheet)
		}
		if tile.Column >= illustrations.Columns || tile.Row >= illustrations.Rows {
			t.Errorf("%s: tile (%d, %d) is off the %d x %d grid", path, tile.Column, tile.Row, illustrations.Columns, illustrations.Rows)
		}
	}
}

// Every sheet listed as redrawn for dark mode is served.
func TestDarkSheetsExist(t *testing.T) {
	for _, sheet := range illustrations.Dark {
		if _, err := public.ReadFile("public/" + illustrationsFolder + "/" + sheet + illustrations.DarkSuffix + ".webp"); err != nil {
			t.Errorf("dark sheet of %s is missing", sheet)
		}
	}
}
