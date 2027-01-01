package aspect_ratio

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func TestFrameHoldsItsChild(t *testing.T) {
	html := Root(element.Text("map")).Element().Render()
	for _, want := range []string{`class="gomix-aspect-ratio"`, `data-scope="aspect-ratio"`, "map"} {
		if !strings.Contains(html, want) {
			t.Errorf("frame lacks %s:\n%s", want, html)
		}
	}
}

func TestRatioSetsTheAspectRatio(t *testing.T) {
	if style := Root().Ratio(2).Element().GetData("style-default"); style != "aspect-ratio:2" {
		t.Errorf("ratio: %q", style)
	}
	if style := Root().RatioWide().Element().GetData("style-default"); !strings.HasPrefix(style, "aspect-ratio:1.77") {
		t.Errorf("wide: %q", style)
	}
}

func TestShortcutsSetTheSameStylesAsOptions(t *testing.T) {
	long := Root().Ratio(RatioSquare).Element().Render()
	short := Root().RatioSquare().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	all := strings.Join(recipe.CSS(theme.Default), "\n")
	for _, rule := range recipe.CSS(theme.Default) {
		assertValidCSS(t, rule)
	}
	for _, want := range []string{"aspect-ratio:4 / 3", "position:relative", "> *", "object-fit:cover"} {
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
