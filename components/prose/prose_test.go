package prose

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"testing"
)

func TestRendersItsChildrenAsTheyAre(t *testing.T) {
	html := Root(element.H2(element.Text("Notes")), element.P(element.Text("Body"))).Element().Render()
	want := `<div class="gomix-prose" data-scope="prose" data-part="root" data-size="md"><h2>Notes</h2><p>Body</p></div>`
	if html != want {
		t.Errorf("got  %s\nwant %s", html, want)
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := Root().Size(SizeLg).Palette(ui.PaletteBlue).Element().Render()
	short := Root().SizeLarge().PaletteBlue().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
}

func TestRecipeStylesDescendants(t *testing.T) {
	checkRecipeCSS(t,
		".gomix-prose *:is(h1){",
		".gomix-prose *:is(:not(pre) > code){",
		".gomix-prose *:is(li)::marker",
		".gomix-prose > *:first-child{margin-top",
		"font-size:2.25em",
		".gomix-prose *:is(:is(h2, h3, h4) + :not(:first-child)){margin-top",
	)
}
