package text

import (
	"github.com/raitucarp/gomix/element"
	"strings"
	"testing"
)

func TestRendersAParagraphUntilAsPicksAnotherElement(t *testing.T) {
	if html := Root(element.Text("Hello")).Element().Render(); !strings.HasPrefix(html, "<p ") || !strings.Contains(html, `class="gomix-text"`) {
		t.Errorf("text is not a paragraph:\n%s", html)
	}
	if html := Root(element.Text("Hello")).AsSpan().Element().Render(); !strings.HasPrefix(html, "<span ") {
		t.Errorf("As(Span) did not render a span:\n%s", html)
	}
}

func TestSetsNoLookUntilAnOptionChoosesOne(t *testing.T) {
	html := Root(element.Text("Hello")).Element().Render()
	for _, attribute := range []string{"data-size", "data-weight", "data-tone"} {
		if strings.Contains(html, attribute) {
			t.Errorf("plain text has %s:\n%s", attribute, html)
		}
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := Root(element.Text("Hello")).As(Label).Size(SizeLg).Weight(WeightBold).Tone(ToneMuted).Element().Render()
	short := Root(element.Text("Hello")).AsLabel().SizeLarge().WeightBold().ToneMuted().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	for _, attribute := range []string{`data-size="lg"`, `data-weight="bold"`, `data-tone="muted"`} {
		if !strings.Contains(short, attribute) {
			t.Errorf("missing %s in %s", attribute, short)
		}
	}
}

func TestTruncationAndLineClamp(t *testing.T) {
	if html := Root(element.Text("Long")).Truncate().Element().Render(); !strings.Contains(html, "data-truncate") {
		t.Errorf("truncated text lacks data-truncate:\n%s", html)
	}
	if html := Root(element.Text("Long")).LineClamp(3).Element().Render(); !strings.Contains(html, "-webkit-line-clamp:3") {
		t.Errorf("clamped text lacks its line clamp:\n%s", html)
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	checkRecipeCSS(t, ".gomix-text[data-truncate]", "text-overflow:ellipsis", `[data-tone="error"]`, `[data-size="2xl"]`)
}
