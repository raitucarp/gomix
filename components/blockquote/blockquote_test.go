package blockquote

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"strings"
	"testing"
)

func quotation() *RootComponent {
	return Root(
		Icon(),
		Content(element.Text("Simplicity is prerequisite for reliability.")).Cite("https://example.com/source"),
		Caption(element.Text("Edsger W. Dijkstra")),
	)
}

func TestRendersAFigureWithABlockquoteAndACaption(t *testing.T) {
	html := quotation().Element().Render()
	for _, want := range []string{"<figure ", "<blockquote ", `cite="https://example.com/source"`, "<figcaption ", `data-glyph="quote"`, `aria-hidden="true"`} {
		if !strings.Contains(html, want) {
			t.Errorf("quotation lacks %s:\n%s", want, html)
		}
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := quotation().Variant(Solid).Align(AlignCenter).Palette(ui.PaletteTeal).Element().Render()
	short := quotation().VariantSolid().AlignCenter().PaletteTeal().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	if !strings.Contains(short, `data-align="center"`) {
		t.Errorf("missing alignment in %s", short)
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	checkRecipeCSS(t, `[data-variant="solid"]`, "border-inline-start-width:4px", `[data-align="end"]`)
}

func TestCiteNamesTheSource(t *testing.T) {
	html := Caption(element.Text("— "), Cite(element.Text("Go Proverbs"))).Element().Render()
	for _, want := range []string{"<cite ", `data-part="cite"`, "Go Proverbs</cite>"} {
		if !strings.Contains(html, want) {
			t.Errorf("caption lacks %s:\n%s", want, html)
		}
	}
}
