package highlight

import (
	"github.com/raitucarp/gomix/components/ui"
	"strings"
	"testing"
)

func marked(html string) []string {
	var found []string
	for _, piece := range strings.Split(html, "<mark")[1:] {
		start := strings.Index(piece, ">") + 1
		found = append(found, piece[start:strings.Index(piece, "</mark>")])
	}
	return found
}

func TestMarksEveryMatchOfEveryQuery(t *testing.T) {
	html := Root("Go is fun. Go is fast.", "Go", "fast").Element().Render()
	if got := strings.Join(marked(html), ","); got != "Go,Go,fast" {
		t.Errorf("marked %q in %s", got, html)
	}
	if !strings.Contains(html, `data-part="match"`) || !strings.Contains(html, " is fun. ") {
		t.Errorf("unexpected rendering:\n%s", html)
	}
}

func TestMatchingOptions(t *testing.T) {
	cases := []struct {
		name      string
		highlight *RootComponent
		want      string
	}{
		{"case-sensitive", Root("Art starts the party", "art"), "art,art"},
		{"ignore case", Root("Art starts the party", "art").IgnoreCase(), "Art,art,art"},
		{"whole words", Root("Art starts the party", "art").IgnoreCase().WholeWords(), "Art"},
		{"first only", Root("one two one", "one").FirstOnly(), "one"},
		{"longest query first", Root("server-rendered", "server", "server-rendered"), "server-rendered"},
		{"special characters", Root("a.b axb", "a.b"), "a.b"},
		{"no query", Root("text"), ""},
	}
	for _, test := range cases {
		if got := strings.Join(marked(test.highlight.Element().Render()), ","); got != test.want {
			t.Errorf("%s: marked %q, want %q", test.name, got, test.want)
		}
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := Root("a b", "a").Variant(Solid).Palette(ui.PaletteBlue).Element().Render()
	short := Root("a b", "a").VariantSolid().PaletteBlue().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	checkRecipeCSS(t, `.gomix-highlight__match[data-variant="subtle"]`)
}
