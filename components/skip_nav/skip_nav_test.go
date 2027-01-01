package skipnav

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/i18n"
	"github.com/raitucarp/gomix/theme"

	"strings"
	"testing"

	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func TestLinkPointsAtTheContent(t *testing.T) {
	html := Root().Element().RenderIn(i18n.English)
	for _, want := range []string{`<a class="gomix-skip-nav"`, `href="#gomix-skip-nav"`, ">Skip to content</a>"} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s:\n%s", want, html)
		}
	}
	content := Content(element.Text("Main")).Element().RenderIn(i18n.English)
	for _, want := range []string{`id="gomix-skip-nav"`, `tabindex="-1"`, ">Main</div>"} {
		if !strings.Contains(content, want) {
			t.Errorf("missing %s:\n%s", want, content)
		}
	}
}

func TestTargetAndIdPairACustomTarget(t *testing.T) {
	link := Root(element.Text("Skip to results")).Target("results").Element().RenderIn(i18n.English)
	content := Content().Id("results").Element().RenderIn(i18n.English)
	if !strings.Contains(link, `href="#results"`) || !strings.Contains(link, ">Skip to results</a>") {
		t.Errorf("unexpected link:\n%s", link)
	}
	if !strings.Contains(content, `id="results"`) {
		t.Errorf("unexpected content:\n%s", content)
	}
}

func TestPaletteIsAShortcut(t *testing.T) {
	if Root().Palette(ui.PaletteGreen).Element().RenderIn(i18n.English) != Root().PaletteGreen().Element().RenderIn(i18n.English) {
		t.Error("shortcut differs from the option")
	}
}

func TestLinkIsHiddenUntilFocused(t *testing.T) {
	css := strings.Join(recipe.CSS(theme.Default), "")
	for _, want := range []string{"overflow:hidden", ":focus", "position:fixed"} {
		if !strings.Contains(css, want) {
			t.Errorf("missing %s in %s", want, css)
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
