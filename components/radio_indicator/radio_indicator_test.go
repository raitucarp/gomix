package radio_indicator

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func TestRendersADecorativeCircleWithADot(t *testing.T) {
	html := Root().Element().Render()
	for _, want := range []string{"<span", `class="gomix-radio-indicator"`, `aria-hidden="true"`, `data-state="unchecked"`, `class="gomix-radio-indicator__dot"`} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s:\n%s", want, html)
		}
	}
}

func TestStatesAreDataAttributes(t *testing.T) {
	cases := map[string]*RootComponent{
		`data-state="checked"`: Root().Checked(),
		"data-disabled":        Root().Disabled(),
		`data-filled="true"`:   Root().Filled(),
	}
	for want, indicator := range cases {
		if html := indicator.Element().Render(); !strings.Contains(html, want) {
			t.Errorf("missing %s:\n%s", want, html)
		}
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := Root().Variant(Outline).Size(SizeSm).Palette(ui.PaletteTeal).Element().Render()
	short := Root().VariantOutline().SizeSmall().PaletteTeal().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	for _, want := range []string{`data-variant="outline"`, `data-size="sm"`, `data-palette="teal"`} {
		if !strings.Contains(short, want) {
			t.Errorf("missing %s", want)
		}
	}
}

func TestFollowsANativeRadioButtonBeforeIt(t *testing.T) {
	all := strings.Join(recipe.CSS(theme.Default), "\n")
	for _, want := range []string{":checked + *", ":disabled + *", "border-radius", `[data-variant="inverted"]`} {
		if !strings.Contains(all, want) {
			t.Errorf("recipe CSS lacks %s:\n%s", want, all)
		}
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	for _, rule := range recipe.CSS(theme.Default) {
		if strings.Contains(rule, ":;") || strings.Contains(rule, ":}") {
			t.Errorf("empty declaration in %q", rule)
		}
		lexer := css.NewParser(parse.NewInputString(rule), false)
		for {
			grammar, _, _ := lexer.Next()
			if grammar == css.ErrorGrammar {
				if err := lexer.Err(); err != nil && err.Error() != "EOF" {
					t.Errorf("invalid CSS %q: %v", rule, err)
				}
				break
			}
		}
	}
}

func TestCirclesUseAValidRadius(t *testing.T) {
	css := strings.Join(recipe.CSS(theme.Default), "")
	if !strings.Contains(css, "border-radius:50%") || strings.Contains(css, "infinity") {
		t.Errorf("expected a 50%% radius:\n%s", css)
	}
}

// TestSizesAreFixed checks that no size is a share of the parent: an
// indicator is a small fixed box, so a width in percent stretches it
// across, or far past, whatever holds it.
func TestSizesAreFixed(t *testing.T) {
	for _, rule := range recipe.CSS(theme.Default) {
		if strings.Contains(rule, "data-size") && strings.Contains(rule, "100%") {
			t.Errorf("a size is a share of the parent: %s", rule)
		}
	}
}
