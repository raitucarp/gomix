package clipboard

import (
	"strings"
	"testing"
	"time"

	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func TestClipboardFillsInItsValue(t *testing.T) {
	html := Root("npm install gomix",
		Label(element.Text("Command")).For("command"),
		Control(Input().Id("command"), Trigger()),
		ValueText(),
	).Element().Render()
	for _, want := range []string{
		`class="gomix-clipboard"`, `data-value="npm install gomix"`,
		`<label`, `for="command"`,
		`<input`, `type="text"`, "readonly", `value="npm install gomix"`, `id="command"`,
		`<button`, `type="button"`, `aria-label="Copy to clipboard"`,
		`data-glyph="copy"`, `data-glyph="check"`, "data-copy-content", "data-copied-content",
		`>npm install gomix</span>`,
		`role="status"`, `data-message="Copied"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("clipboard lacks %s:\n%s", want, html)
		}
	}
	if strings.Index(html, "<input") > strings.Index(html, "<button") {
		t.Errorf("control lost its order:\n%s", html)
	}
}

func TestOptionsSetTheirAttributes(t *testing.T) {
	html := Root("x", Trigger(Indicator().Copied(element.Text("Copied!")), element.Text("Copy")).Label("Copy the link").Disabled()).
		Timeout(3 * time.Second).CopiedMessage("Link copied").Element().Render()
	for _, want := range []string{`data-timeout="3000"`, `data-message="Link copied"`, `aria-label="Copy the link"`, "disabled", "Copied!", ">Copy<"} {
		if !strings.Contains(html, want) {
			t.Errorf("clipboard lacks %s:\n%s", want, html)
		}
	}
	if strings.Contains(html, `data-glyph="check"`) {
		t.Errorf("Copied did not replace the check mark:\n%s", html)
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := Root("x", Trigger()).Size(SizeLg).Palette(ui.PaletteBlue).Element().Render()
	short := Root("x", Trigger()).SizeLarge().PaletteBlue().Element().Render()
	if long != short || !strings.Contains(short, `data-size="lg"`) {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
}

func TestScriptIsEmbedded(t *testing.T) {
	source, err := scripts.ReadFile("scripts/clipboard-copy.js")
	if err != nil || !strings.Contains(string(source), "clipboard-copy") {
		t.Errorf("script missing: %v", err)
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	assertValidRecipe(t, recipe.CSS(theme.Default))
	all := strings.Join(recipe.CSS(theme.Default), "\n")
	if !strings.Contains(all, "[data-copied]") || !strings.Contains(all, "[data-copied-content]") {
		t.Errorf("recipe CSS lacks the copied state:\n%s", all)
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
