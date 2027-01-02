package behavior

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/styles"
)

func TestAnchorResetsInsetBeforePositioning(t *testing.T) {
	content := element.Div().Element()
	Anchor(element.Button().Element(), content, "menu-1", Bottom)
	if style := content.GetData("style-default"); !strings.Contains(style, "inset:auto") {
		t.Errorf("content style %q does not reset inset", style)
	}
}

func TestAnchoringAgainReplacesThePosition(t *testing.T) {
	trigger, content := element.Button().Element(), element.Div().Element()
	content.Style(styles.TextSm())
	Anchor(trigger, content, "menu-1", BottomStart)
	Anchor(trigger, content, "menu-1", TopEnd)

	style := content.GetData("style-default")
	for _, property := range []string{"position:", "inset:", "margin:", "position-anchor:", "position-area:", "position-try-fallbacks:"} {
		if count := strings.Count(";"+style, ";"+property); count != 1 {
			t.Errorf("content declares %s %d times: %q", property, count, style)
		}
	}
	if !strings.Contains(style, "position-area:top span-x-start") || strings.Contains(style, "bottom span-x-end") {
		t.Errorf("content keeps the old placement: %q", style)
	}
	if !strings.Contains(style, "font-size:") {
		t.Errorf("anchoring dropped the content's own styles: %q", style)
	}
	if anchorStyle := trigger.GetData("style-default"); strings.Count(anchorStyle, "anchor-name:") != 1 {
		t.Errorf("anchor declares anchor-name more than once: %q", anchorStyle)
	}
	if content.GetData("placement") != "top-end" || !strings.Contains(content.GetAttribute("x-init"), `"top-end"`) {
		t.Errorf("content keeps the old placement attributes: %s", content.Render())
	}
}

func TestAnchoringTwiceGivesTheSameClassAsOnce(t *testing.T) {
	once, twice := element.Div().Element(), element.Div().Element()
	Anchor(element.Button().Element(), once, "a", Bottom)
	Anchor(element.Button().Element(), twice, "a", Bottom)
	Anchor(element.Button().Element(), twice, "a", Bottom)
	if once.Render() != twice.Render() {
		t.Errorf("anchoring twice differs from once:\n%s\n%s", once.Render(), twice.Render())
	}
}
