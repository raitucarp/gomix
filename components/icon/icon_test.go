package icon

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/components/internal/glyph"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func TestIconIsDecorativeUntilLabelled(t *testing.T) {
	html := Glyph(glyph.Check).Element().Render()
	for _, want := range []string{"<svg", `class="`, "gomix-icon", `data-scope="icon"`, `aria-hidden="true"`, `data-glyph="check"`} {
		if !strings.Contains(html, want) {
			t.Errorf("icon lacks %s:\n%s", want, html)
		}
	}
	labelled := Glyph(glyph.Check).Label("Done").Element().Render()
	if strings.Contains(labelled, "aria-hidden") || !strings.Contains(labelled, `role="img"`) || !strings.Contains(labelled, `aria-label="Done"`) {
		t.Errorf("labelled icon:\n%s", labelled)
	}
}

func TestRootWrapsAnySvg(t *testing.T) {
	html := Root(element.Svg().ViewBox(0, 0, 24, 24)).Size(SizeLg).Element().Render()
	if !strings.HasPrefix(html, "<svg") || !strings.Contains(html, `viewBox="0 0 24 24"`) || !strings.Contains(html, `data-size="lg"`) {
		t.Errorf("icon:\n%s", html)
	}
}

func TestPaletteColoursTheIcon(t *testing.T) {
	html := Glyph(glyph.Check).Palette(ui.PaletteGreen).Element().Render()
	if !strings.Contains(html, `data-palette="green"`) || !strings.Contains(html, `data-color="palette"`) {
		t.Errorf("icon:\n%s", html)
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := Glyph(glyph.Check).Size(SizeXl).Color(ColorMuted).Rotate(Rotate90).Flip(FlipHorizontal).Spin().Element().Render()
	short := Glyph(glyph.Check).SizeExtraLarge().ColorMuted().Rotate90().FlipHorizontal().Spin().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	for _, attribute := range []string{`data-size="xl"`, `data-color="muted"`, `data-rotate="90"`, `data-flip="horizontal"`, "data-spin"} {
		if !strings.Contains(short, attribute) {
			t.Errorf("missing %s", attribute)
		}
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	assertValidRecipe(t, recipe.CSS(theme.Default))
	all := strings.Join(recipe.CSS(theme.Default), "\n")
	for _, want := range []string{"1em", "prefers-reduced-motion: no-preference", "rotate"} {
		if !strings.Contains(all, want) {
			t.Errorf("recipe CSS lacks %s:\n%s", want, all)
		}
	}
}

// assertValidRecipe fails the test if a rule does not parse as CSS or has a
// declaration without a value.
func assertValidRecipe(t *testing.T, rules []string) {
	t.Helper()
	for _, rule := range rules {
		lexer := css.NewParser(parse.NewInputString(rule), false)
		for {
			grammar, _, data := lexer.Next()
			if grammar == css.ErrorGrammar {
				if err := lexer.Err(); err != nil && err.Error() != "EOF" {
					t.Errorf("invalid CSS %q: %v", rule, err)
				}
				break
			}
			if grammar == css.DeclarationGrammar && len(lexer.Values()) == 0 {
				t.Errorf("empty declaration %s in %q", data, rule)
			}
		}
	}
}
