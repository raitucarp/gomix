package badge

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func TestBadgeIsASpanWithItsContent(t *testing.T) {
	html := Root(element.Text("New")).Element().Render()
	for _, want := range []string{"<span", `class="gomix-badge"`, `data-scope="badge"`, `data-part="root"`, ">New</span>"} {
		if !strings.Contains(html, want) {
			t.Errorf("badge lacks %s:\n%s", want, html)
		}
	}
}

func TestDefaultsAreSubtleAndSmall(t *testing.T) {
	html := Root(element.Text("New")).Element().Render()
	for _, want := range []string{`data-variant="subtle"`, `data-size="sm"`} {
		if !strings.Contains(html, want) {
			t.Errorf("badge lacks default %s:\n%s", want, html)
		}
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := Root(element.Text("New")).Variant(Solid).Size(SizeLg).Palette(ui.PaletteGreen).Element().Render()
	short := Root(element.Text("New")).VariantSolid().SizeLarge().PaletteGreen().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	for _, attribute := range []string{`data-variant="solid"`, `data-size="lg"`, `data-palette="green"`} {
		if !strings.Contains(short, attribute) {
			t.Errorf("missing %s", attribute)
		}
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	assertValidRecipe(t, recipe.CSS(theme.Default))
	all := strings.Join(recipe.CSS(theme.Default), "\n")
	for _, want := range []string{".gomix-badge", `[data-variant="surface"]`, `[data-size="xs"]`, "var(--gomix-palette-fill)"} {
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
