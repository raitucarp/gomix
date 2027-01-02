package styles

import "testing"

// TestKeywordUtilitiesMatchTailwind checks utilities that once wrote a
// misspelt keyword or the keyword of another property against the CSS
// Tailwind CSS v4 writes.
func TestKeywordUtilitiesMatchTailwind(t *testing.T) {
	cases := []struct {
		name string
		prop ApplyProp
		want string
	}{
		{"JustifyAround()", JustifyAround(), ".c{justify-content:space-around}"},
		{"PlaceContentAround()", PlaceContentAround(), ".c{place-content:space-around}"},
		{"HyphensNone()", HyphensNone(), ".c{hyphens:none}"},
		{"HyphensManual()", HyphensManual(), ".c{hyphens:manual}"},
		{"HyphensAuto()", HyphensAuto(), ".c{hyphens:auto}"},
		{"BgLocal()", BgLocal(), ".c{background-attachment:local}"},
		{"OutlineHidden()", OutlineHidden(), ".c{outline:2px solid transparent;outline-offset:2px}"},
	}
	for _, c := range cases {
		if css := renderCSS(t, ".c", c.prop); css != c.want {
			t.Errorf("%s:\n got %s\nwant %s", c.name, css, c.want)
		}
	}
}
