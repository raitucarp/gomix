package kbd

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"strings"
	"testing"
)

func TestRendersAKbdElement(t *testing.T) {
	html := Root(element.Text("Esc")).Element().Render()
	if !strings.HasPrefix(html, `<kbd class="gomix-kbd"`) || !strings.Contains(html, `data-variant="raised"`) {
		t.Errorf("unexpected key:\n%s", html)
	}
}

func TestGroupNestsKeysWithSeparators(t *testing.T) {
	html := Group(Root(element.Text("Ctrl")), Root(element.Text("Shift")), Root(element.Text("P"))).Element().Render()
	if !strings.HasPrefix(html, `<kbd class="gomix-kbd__group"`) || strings.Count(html, ">+</span>") != 2 || strings.Count(html, `class="gomix-kbd"`) != 3 {
		t.Errorf("unexpected group:\n%s", html)
	}
	if html := Group(Root(element.Text("G")), Root(element.Text("I"))).Separator("then").Element().Render(); !strings.Contains(html, ">then</span>") || strings.Contains(html, ">+<") {
		t.Errorf("separator not replaced:\n%s", html)
	}
}

func TestGroupOptionsApplyToEveryKey(t *testing.T) {
	html := Group(Root(element.Text("Ctrl")), Root(element.Text("K"))).VariantOutline().SizeSmall().Element().Render()
	if strings.Count(html, `data-variant="outline"`) != 2 || strings.Count(html, `data-size="sm"`) != 2 {
		t.Errorf("group options not applied to keys:\n%s", html)
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := Root(element.Text("K")).Variant(Surface).Size(SizeLg).Palette(ui.PaletteBlue).Element().Render()
	short := Root(element.Text("K")).VariantSurface().SizeLarge().PaletteBlue().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	checkRecipeCSS(t, `[data-variant="raised"]{color:var(--gomix-palette-ink);background-color:var(--gomix-palette-surface-soft);border-color:var(--gomix-palette-surface-strong);border-bottom-width:2px;border-inline-width:1px;border-top-width:1px`, ".gomix-kbd__group")
}

func TestKeysAreGrayUntilAPaletteReachesThem(t *testing.T) {
	if html := Root(element.Text("K")).Element().Render(); !strings.Contains(html, `data-palette="gray"`) {
		t.Errorf("key is not gray by default:\n%s", html)
	}
	html := Group(Root(element.Text("Ctrl")), Root(element.Text("K"))).PalettePurple().Element().Render()
	if strings.Count(html, `data-palette="purple"`) != 3 || strings.Contains(html, "gray") {
		t.Errorf("group palette did not reach every key:\n%s", html)
	}
}
