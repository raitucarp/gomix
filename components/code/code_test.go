package code

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"testing"
)

// Code is gray until Palette chooses another colour.
func TestRendersACodeElement(t *testing.T) {
	html := Root(element.Text("go generate")).Element().Render()
	want := `<code class="gomix-code" data-scope="code" data-part="root" data-size="sm" data-variant="subtle" data-palette="gray">go generate</code>`
	if html != want {
		t.Errorf("got  %s\nwant %s", html, want)
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := Root(element.Text("x")).Variant(Surface).Size(SizeLg).Palette(ui.PalettePurple).Element().Render()
	short := Root(element.Text("x")).VariantSurface().SizeLarge().PalettePurple().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
}

func TestRecipeUndoesTheChipInsidePre(t *testing.T) {
	checkRecipeCSS(t, `:where(pre) .gomix-code[data-variant="solid"]{border-radius:0;color:inherit;padding:calc(var(--spacing) * 0);background-color:transparent`, `[data-variant="outline"]`)
}
