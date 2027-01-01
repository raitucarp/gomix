package list

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"strings"
	"testing"
)

func features() *RootComponent {
	return Root(
		Item(element.Text("Server rendering")),
		Item(element.Text("Static generation")),
		Item(element.Text("No build step")),
	)
}

func TestRendersAnUnorderedListUntilOrdered(t *testing.T) {
	if html := features().Element().Render(); !strings.HasPrefix(html, "<ul ") || strings.Count(html, "<li ") != 3 {
		t.Errorf("unexpected list:\n%s", html)
	}
	html := features().Ordered().Start(4).Element().Render()
	if !strings.HasPrefix(html, "<ol ") || !strings.Contains(html, `start="4"`) {
		t.Errorf("unexpected ordered list:\n%s", html)
	}
}

func TestIndicatorReplacesMarkersButItemsKeepTheirOwn(t *testing.T) {
	list := Root(
		Item(element.Text("Included")),
		Item(element.Text("Not included")).IndicatorClose(),
	).IndicatorCheck()
	html := list.Element().Render()
	if !strings.Contains(html, `data-marker="none"`) || strings.Count(html, `data-part="indicator"`) != 2 {
		t.Errorf("unexpected indicators:\n%s", html)
	}
	if !strings.Contains(html, `data-glyph="check"`) || !strings.Contains(html, `data-glyph="close"`) {
		t.Errorf("items lack their own indicators:\n%s", html)
	}
	if strings.Index(html, `data-glyph="check"`) > strings.Index(html, "Included") {
		t.Errorf("indicator is not before the item's text:\n%s", html)
	}
}

func TestAnItemHasOneIndicator(t *testing.T) {
	html := Item(element.Text("Star")).IndicatorDot().IndicatorStar().Element().Render()
	if strings.Count(html, `data-part="indicator"`) != 1 || !strings.Contains(html, `data-glyph="star"`) {
		t.Errorf("item indicator not replaced:\n%s", html)
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := features().Marker(MarkerUpperRoman).Palette(ui.PaletteGreen).Element().Render()
	short := features().MarkerUpperRoman().PaletteGreen().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	checkRecipeCSS(t, `[data-marker="upper-roman"]{list-style-type:upper-roman}`, "::marker", ".gomix-list__item:has(> .gomix-list__indicator)")
}

func TestItemsWithTheirOwnIconsLeaveNoRoomForMarkers(t *testing.T) {
	if html := Root(Item(element.Text("Yes")).IndicatorCheck(), Item(element.Text("No")).IndicatorClose()).Element().Render(); !strings.Contains(html, `data-marker="none"`) {
		t.Errorf("list of icons keeps its markers:\n%s", html)
	}
	if html := Root(Item(element.Text("Yes")).IndicatorCheck(), Item(element.Text("Plain"))).Element().Render(); strings.Contains(html, "data-marker") {
		t.Errorf("list with a plain item lost its markers:\n%s", html)
	}
}
