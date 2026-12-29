package link

import (
	"strings"
	"testing"
)

func TestRendersAnAnchorWithItsAddress(t *testing.T) {
	html := Root(Text("Guides")).Href("/guides").Element().Render()
	if !strings.HasPrefix(html, "<a ") || !strings.Contains(html, `href="/guides"`) || !strings.Contains(html, `data-variant="plain"`) {
		t.Errorf("unexpected link:\n%s", html)
	}
}

func TestExternalOpensSafelyInANewTabAndSaysSo(t *testing.T) {
	html := Root(Text("Chakra UI")).Href("https://chakra-ui.com").External().External().Element().Render()
	for _, want := range []string{`target="_blank"`, `rel="noopener noreferrer"`, `data-glyph="external-link"`, "opens in a new tab"} {
		if !strings.Contains(html, want) {
			t.Errorf("external link lacks %s:\n%s", want, html)
		}
	}
	if strings.Count(html, "opens in a new tab") != 1 {
		t.Errorf("External applied twice:\n%s", html)
	}
}

func TestCurrentMarksThePage(t *testing.T) {
	if html := Root(Text("Home")).Current().Element().Render(); !strings.Contains(html, `aria-current="page"`) {
		t.Errorf("current link lacks aria-current:\n%s", html)
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := Root(Text("Guides")).Variant(Underlined).Palette(PaletteTeal).Element().Render()
	short := Root(Text("Guides")).VariantUnderlined().PaletteTeal().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	checkRecipeCSS(t, `[data-variant="underlined"]`, "text-decoration-line:underline", "outline-offset:2px", "[aria-current]", "overflow:hidden")
}
