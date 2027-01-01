package clientonly

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func TestCloaksTheContentAndShowsTheFallbackUntilAlpineStarts(t *testing.T) {
	html := Root(element.Text("Live chart")).Fallback(element.Text("Loading")).Element().Render()
	for _, want := range []string{
		`<div class="gomix-client-only"`,
		`x-data="{}"`,
		`data-part="content" x-cloak="">Live chart</div>`,
		`data-part="fallback">Loading</div>`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s:\n%s", want, html)
		}
	}
	if strings.Index(html, "Live chart") > strings.Index(html, "Loading") {
		t.Errorf("the fallback follows the content, which its selector relies on:\n%s", html)
	}
}

func TestFallbackShowsOnlyAfterCloakedContent(t *testing.T) {
	css := strings.Join(recipe.CSS(theme.Default), "")
	for _, want := range []string{"[x-cloak] + *", "display:none", "display:contents"} {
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
