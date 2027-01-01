package mark

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"strings"
	"testing"
)

func TestRendersAYellowMarkUntilPaletteChoosesAnother(t *testing.T) {
	html := Root(element.Text("match")).Element().Render()
	if !strings.HasPrefix(html, "<mark ") || !strings.Contains(html, `data-palette="yellow"`) || !strings.Contains(html, `data-variant="subtle"`) {
		t.Errorf("unexpected mark:\n%s", html)
	}
	if html := Root(element.Text("match")).PaletteGreen().Element().Render(); !strings.Contains(html, `data-palette="green"`) || strings.Contains(html, "yellow") {
		t.Errorf("palette not replaced:\n%s", html)
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := Root(element.Text("x")).Variant(TextOnly).Palette(ui.PaletteRed).Element().Render()
	short := Root(element.Text("x")).VariantTextOnly().PaletteRed().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	checkRecipeCSS(t, `[data-variant="solid"]`, `[data-variant="text-only"]`)
}
