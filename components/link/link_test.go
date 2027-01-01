package link

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/i18n"
	"strings"
	"testing"
)

func TestRendersAnAnchorWithItsAddress(t *testing.T) {
	html := Root(element.Text("Guides")).Href("/guides").Element().Render()
	if !strings.HasPrefix(html, "<a ") || !strings.Contains(html, `href="/guides"`) || !strings.Contains(html, `data-variant="plain"`) {
		t.Errorf("unexpected link:\n%s", html)
	}
}

func TestExternalOpensSafelyInANewTabAndSaysSo(t *testing.T) {
	html := Root(element.Text("Open UI")).Href("https://open-ui.org").External().External().Element().Render()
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
	if html := Root(element.Text("Home")).Current().Element().Render(); !strings.Contains(html, `aria-current="page"`) {
		t.Errorf("current link lacks aria-current:\n%s", html)
	}
}

func TestLanguageNamesTheLanguageOfThePageAndOfTheWords(t *testing.T) {
	html := Root(element.Text("Bahasa Indonesia")).Href("/id/").Language(i18n.Indonesian).Element().Render()
	for _, want := range []string{`hreflang="id"`, `lang="id"`} {
		if !strings.Contains(html, want) {
			t.Errorf("language link lacks %s:\n%s", want, html)
		}
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := Root(element.Text("Guides")).Variant(Underlined).Palette(ui.PaletteTeal).Element().Render()
	short := Root(element.Text("Guides")).VariantUnderlined().PaletteTeal().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	checkRecipeCSS(t, `[data-variant="underlined"]`, "text-decoration-line:underline", "outline-offset:2px", "[aria-current]", "overflow:hidden")
}
