package separator

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func TestSeparatorIsAHorizontalRule(t *testing.T) {
	html := Root().Element().Render()
	for _, want := range []string{"<hr", `class="gomix-separator"`, `data-variant="solid"`, `data-size="sm"`, `data-orientation="horizontal"`} {
		if !strings.Contains(html, want) {
			t.Errorf("separator lacks %s:\n%s", want, html)
		}
	}
	if strings.Contains(html, "aria-orientation") {
		t.Errorf("a horizontal hr needs no aria-orientation:\n%s", html)
	}
}

func TestVerticalSeparatorSaysSo(t *testing.T) {
	html := Root().OrientationVertical().Element().Render()
	if !strings.Contains(html, `aria-orientation="vertical"`) || !strings.Contains(html, `data-orientation="vertical"`) {
		t.Errorf("vertical separator:\n%s", html)
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := Root().Variant(Dashed).Size(SizeLg).Orientation(ui.OrientationVertical).Element().Render()
	short := Root().VariantDashed().SizeLarge().OrientationVertical().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	for _, attribute := range []string{`data-variant="dashed"`, `data-size="lg"`} {
		if !strings.Contains(short, attribute) {
			t.Errorf("missing %s in %s", attribute, short)
		}
	}
}

func TestLabelSitsBetweenTwoDecorativeLines(t *testing.T) {
	html := Root().OrientationVertical().Label(element.Text("or")).Element().Render()
	for _, want := range []string{"<div", `data-labelled="true"`, `data-part="label"`, ">or<"} {
		if !strings.Contains(html, want) {
			t.Errorf("labelled separator lacks %s:\n%s", want, html)
		}
	}
	if strings.Count(html, `data-part="line"`) != 2 || strings.Count(html, `aria-hidden="true"`) != 2 {
		t.Errorf("expected two hidden lines:\n%s", html)
	}
	if strings.Contains(html, "<hr") || strings.Contains(html, "aria-orientation") {
		t.Errorf("a labelled separator is not an hr:\n%s", html)
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	all := strings.Join(recipe.CSS(theme.Default), "\n")
	for _, rule := range recipe.CSS(theme.Default) {
		assertValidCSS(t, rule)
	}
	for _, want := range []string{"--gomix-separator-thickness:1px", "--gomix-separator-thickness:0.5px", "border-top-width:var(--gomix-separator-thickness)", "border-style:dashed", "border-inline-start-width:var(--gomix-separator-thickness)"} {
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
