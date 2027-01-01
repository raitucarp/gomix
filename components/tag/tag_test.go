package tag

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func design() *RootComponent {
	return Root(
		StartElement(element.Text("#")),
		Label(element.Text("design")),
		EndElement(CloseTrigger().Label("Remove design")),
	)
}

func TestTagRendersItsPartsInOrder(t *testing.T) {
	html := design().Element().Render()
	order := []string{`class="gomix-tag"`, `data-part="start-element"`, `data-part="label"`, `data-part="end-element"`, `data-part="close-trigger"`}
	at := 0
	for _, want := range order {
		index := strings.Index(html[at:], want)
		if index < 0 {
			t.Fatalf("want %s after position %d in:\n%s", want, at, html)
		}
		at += index
	}
}

func TestCloseTriggerIsALabelledButton(t *testing.T) {
	html := CloseTrigger().Element().Render()
	for _, want := range []string{"<button", `type="button"`, `aria-label="Remove"`, `data-glyph="close"`, `aria-hidden="true"`} {
		if !strings.Contains(html, want) {
			t.Errorf("close trigger lacks %s:\n%s", want, html)
		}
	}
	if html := CloseTrigger().Label("Remove design").Disabled().Element().Render(); !strings.Contains(html, `aria-label="Remove design"`) || !strings.Contains(html, "disabled") {
		t.Errorf("close trigger ignores its label or disabled state:\n%s", html)
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := design().Variant(Solid).Size(SizeXl).Palette(ui.PaletteBlue).Element().Render()
	short := design().VariantSolid().SizeExtraLarge().PaletteBlue().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	for _, attribute := range []string{`data-variant="solid"`, `data-size="xl"`, `data-palette="blue"`} {
		if !strings.Contains(short, attribute) {
			t.Errorf("missing %s", attribute)
		}
	}
	if html := design().Element().Render(); !strings.Contains(html, `data-variant="surface"`) || !strings.Contains(html, `data-size="md"`) {
		t.Errorf("tag lacks its defaults:\n%s", html)
	}
}

func TestCloseScriptIsBundled(t *testing.T) {
	script, err := behavior.Script()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(script, "tag-close") {
		t.Error("the close trigger's script is not in the behaviour bundle")
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	assertValidRecipe(t, recipe.CSS(theme.Default))
	all := strings.Join(recipe.CSS(theme.Default), "\n")
	for _, want := range []string{".gomix-tag__close-trigger", ".gomix-tag:is([hidden])", "display:none", `[data-variant="surface"]`} {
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
