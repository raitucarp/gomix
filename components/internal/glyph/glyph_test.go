package glyph

import (
	"testing"

	"github.com/raitucarp/gomix/icons"
	lu "github.com/raitucarp/gomix/icons/lucide"
)

func TestEveryGlyphRenders(t *testing.T) {
	for name := range defaults {
		el := Render(name)
		if el == nil || el.GetNode().Data != "svg" {
			t.Fatalf("%s did not render an svg", name)
		}
		for attr, want := range map[string]string{"width": "1em", "height": "1em", "aria-hidden": "true", "data-glyph": string(name)} {
			if got := el.GetAttribute(attr); got != want {
				t.Errorf("%s: %s = %q, want %q", name, attr, got, want)
			}
		}
	}
}

func TestReplace(t *testing.T) {
	t.Cleanup(func() { replacements.icons = nil })
	Replace(Check, func() icons.IsIcon { return lu.LuSmile() })

	if got := Render(Check).Render(); got == Render(Close).Render() || got == "" {
		t.Fatal("replacement not rendered")
	}
	if Render("no-such-glyph") != nil {
		t.Error("unknown glyph must render nil")
	}
}
