package call_to_action

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"

	"strings"
	"testing"
)

func band() *RootComponent {
	return Root(
		Actions(element.Span(element.Text("Start for free"))),
		Title(element.Text("Ready for a calmer week?")),
		Description(element.Text("No card needed.")),
	)
}

func TestCallToActionWritesItsParts(t *testing.T) {
	html := band().Element().Render()
	for _, want := range []string{
		"<section", "gomix-call-to-action__content", "<h2", "gomix-call-to-action__title",
		"gomix-call-to-action__description", "gomix-call-to-action__actions",
		`data-variant="subtle"`, `data-layout="centered"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("call to action lacks %s:\n%s", want, html)
		}
	}
}

// The actions follow the text, wherever they are given.
func TestActionsFollowTheText(t *testing.T) {
	html := band().Element().Render()
	if strings.Index(html, "gomix-call-to-action__actions") < strings.Index(html, "gomix-call-to-action__description") {
		t.Errorf("the actions come before the text:\n%s", html)
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := band().Variant(Solid).Layout(LayoutSplit).Palette(ui.PaletteTeal).Element().Render()
	short := band().VariantSolid().LayoutSplit().PaletteTeal().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	if !strings.Contains(long, `data-palette="teal"`) {
		t.Errorf("the palette is not set:\n%s", long)
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	for _, rule := range recipe.CSS(theme.Default) {
		if strings.Contains(rule, "pxpx") || strings.Contains(rule, "%!") || strings.Contains(rule, ":;") {
			t.Errorf("malformed rule %q", rule)
		}
	}
}
