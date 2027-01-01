package heading

import (
	"github.com/raitucarp/gomix/element"
	"strings"
	"testing"
)

func TestRendersALevelTwoHeadingUntilAsPicksAnother(t *testing.T) {
	if html := Root(element.Text("Pricing")).Element().Render(); !strings.HasPrefix(html, "<h2 ") {
		t.Errorf("heading is not an h2:\n%s", html)
	}
	for level, tag := range map[Level]string{Level1: "<h1 ", Level4: "<h4 ", Level6: "<h6 "} {
		if html := Root(element.Text("Pricing")).As(level).Element().Render(); !strings.HasPrefix(html, tag) {
			t.Errorf("As(%s) rendered %s", level, html)
		}
	}
}

func TestDefaultsToExtraLargeSemibold(t *testing.T) {
	html := Root(element.Text("Pricing")).Element().Render()
	if !strings.Contains(html, `data-size="xl"`) || !strings.Contains(html, `data-weight="semibold"`) {
		t.Errorf("heading lacks its default size and weight:\n%s", html)
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := Root(element.Text("Pricing")).As(Level1).Size(Size7xl).Weight(WeightBold).Element().Render()
	short := Root(element.Text("Pricing")).AsLevel1().SizeSevenExtraLarge().WeightBold().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	if !strings.Contains(short, `data-size="7xl"`) {
		t.Errorf("missing size in %s", short)
	}
}

func TestTruncationAndLineClamp(t *testing.T) {
	if html := Root(element.Text("Long")).Truncate().Element().Render(); !strings.Contains(html, "data-truncate") {
		t.Errorf("truncated heading lacks data-truncate:\n%s", html)
	}
	if html := Root(element.Text("Long")).LineClamp(2).Element().Render(); !strings.Contains(html, "-webkit-line-clamp:2") {
		t.Errorf("clamped heading lacks its line clamp:\n%s", html)
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	checkRecipeCSS(t, ".gomix-heading", `[data-size="7xl"]`, "var(--text-7xl)", "font-weight")
}
