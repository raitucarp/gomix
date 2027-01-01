package visuallyhidden

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func TestRootWrapsChildrenInAHiddenSpan(t *testing.T) {
	html := Root(element.Text("Close the dialog")).Element().Render()
	for _, want := range []string{"<span", `class="gomix-visually-hidden"`, `data-part="root"`, "Close the dialog"} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s:\n%s", want, html)
		}
	}
}

func TestOfHidesTheElementItselfWithoutAWrapper(t *testing.T) {
	html := Of(element.Input().Type("checkbox")).Element().Render()
	if !strings.HasPrefix(html, "<input") || !strings.Contains(html, `class="gomix-visually-hidden"`) || strings.Contains(html, "<span") {
		t.Errorf("expected the input itself hidden:\n%s", html)
	}
}

func TestFocusableShowsOnFocus(t *testing.T) {
	html := Root(element.Text("Skip")).Focusable().Element().Render()
	if !strings.Contains(html, `data-focusable="true"`) {
		t.Errorf("focusable is not marked:\n%s", html)
	}
	all := strings.Join(recipe.CSS(theme.Default), "\n")
	for _, want := range []string{"clip", "overflow:hidden", `[data-focusable="true"]:focus`, `[data-focusable="true"]:focus-within`} {
		if !strings.Contains(all, want) {
			t.Errorf("recipe CSS lacks %s:\n%s", want, all)
		}
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	for _, rule := range recipe.CSS(theme.Default) {
		checkRule(t, rule)
	}
}

func checkRule(t *testing.T, rule string) {
	t.Helper()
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
			return
		}
	}
}
