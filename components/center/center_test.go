package center

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func TestCenterHoldsItsChildren(t *testing.T) {
	html := Root(element.Text("3")).Element().Render()
	for _, want := range []string{`class="gomix-center"`, `data-scope="center"`, ">3<"} {
		if !strings.Contains(html, want) {
			t.Errorf("center lacks %s:\n%s", want, html)
		}
	}
}

func TestSquareAndCircleHaveEqualSides(t *testing.T) {
	square := Root().Square(10).Element().GetData("style-default")
	circle := Root().Circle(10).Element().GetData("style-default")
	for _, style := range []string{square, circle} {
		if !strings.Contains(style, "width:calc(var(--spacing) * 10)") || !strings.Contains(style, "height:calc(var(--spacing) * 10)") {
			t.Errorf("sides are not equal: %q", style)
		}
	}
	if !strings.Contains(circle, "border-radius") || strings.Contains(square, "border-radius") {
		t.Errorf("only the circle is round: %q, %q", square, circle)
	}
}

func TestInlineSetsItsAttribute(t *testing.T) {
	if html := Root().Inline().Element().Render(); !strings.Contains(html, `data-inline="true"`) {
		t.Errorf("inline: %s", html)
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	all := strings.Join(recipe.CSS(theme.Default), "\n")
	for _, rule := range recipe.CSS(theme.Default) {
		assertValidCSS(t, rule)
	}
	for _, want := range []string{"align-items:center", "justify-content:center", "display:inline-flex"} {
		if !strings.Contains(all, want) {
			t.Errorf("recipe CSS lacks %s:\n%s", want, all)
		}
	}
}

func assertValidCSS(t *testing.T, rule string) {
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
