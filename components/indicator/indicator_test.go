package indicator

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func TestIndicatorSitsAtTheTopEndByDefault(t *testing.T) {
	html := Root(element.Text("3")).Element().Render()
	for _, want := range []string{`class="gomix-indicator"`, `data-placement="top-end"`, ">3<"} {
		if !strings.Contains(html, want) {
			t.Errorf("indicator lacks %s:\n%s", want, html)
		}
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := Root().Placement(PlacementBottomStart).Element().Render()
	short := Root().PlacementBottomStart().Element().Render()
	if long != short || !strings.Contains(short, `data-placement="bottom-start"`) {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
}

func TestOffsetsMoveTheIndicatorInwards(t *testing.T) {
	cases := map[*RootComponent][]string{
		Root().Offset(2):  {"margin-inline:calc(var(--spacing) * 2)", "margin-block:calc(var(--spacing) * 2)"},
		Root().OffsetX(3): {"margin-inline:calc(var(--spacing) * 3)"},
		Root().OffsetY(1): {"margin-block:calc(var(--spacing) * 1)"},
	}
	for indicator, wants := range cases {
		style := indicator.Element().GetData("style-default")
		for _, want := range wants {
			if !strings.Contains(style, want) {
				t.Errorf("style %q lacks %q", style, want)
			}
		}
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	all := strings.Join(recipe.CSS(theme.Default), "\n")
	for _, rule := range recipe.CSS(theme.Default) {
		assertValidCSS(t, rule)
	}
	for _, want := range []string{
		"position:absolute", `[data-placement="top-end"]`, "inset-inline-end:", "--translate-x:50%;--translate-y:-50%",
		"--translate-x:-50%;--translate-y:-50%", "[dir=rtl]", "top:calc(0.5 * 100%)",
	} {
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
