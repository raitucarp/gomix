package portal

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func TestTeleportsTheContentToTheBody(t *testing.T) {
	html := Root(element.Text("Toast")).Element().Render()
	for _, want := range []string{
		`<div class="gomix-portal"`,
		`x-data="{}"`,
		`<template x-teleport="body">`,
		`data-part="content">Toast</div></template>`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s:\n%s", want, html)
		}
	}
}

func TestContainerChoosesWhereTheContentGoes(t *testing.T) {
	html := Root(element.Text("Toast")).Container("#toasts").Element().Render()
	if !strings.Contains(html, `x-teleport="#toasts"`) {
		t.Errorf("expected the container selector:\n%s", html)
	}
}

func TestDisabledLeavesTheContentInPlace(t *testing.T) {
	html := Root(element.Text("Toast")).Disabled().Element().Render()
	if strings.Contains(html, "template") || strings.Contains(html, "x-teleport") || strings.Contains(html, "x-data") {
		t.Errorf("a disabled portal renders its content in place:\n%s", html)
	}
	if !strings.Contains(html, ">Toast</div></div>") {
		t.Errorf("missing content:\n%s", html)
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
