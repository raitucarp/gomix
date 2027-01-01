package simple_grid

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"github.com/raitucarp/gomix/value"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func phases() *RootComponent {
	return Root(element.Text("Plan"), element.Text("Build"), element.Text("Ship"))
}

func TestSimpleGridHoldsItsChildren(t *testing.T) {
	html := phases().Element().Render()
	for _, want := range []string{`class="gomix-simple-grid"`, `data-scope="simple-grid"`, "Plan", "Ship"} {
		if !strings.Contains(html, want) {
			t.Errorf("simple grid lacks %s:\n%s", want, html)
		}
	}
}

func TestColumnsAreEqual(t *testing.T) {
	if style := phases().Columns(3).Element().GetData("style-default"); style != "grid-template-columns:repeat(3, minmax(0, 1fr))" {
		t.Errorf("columns: %q", style)
	}
}

func TestMinChildWidthFitsAsManyColumnsAsThereIsRoomFor(t *testing.T) {
	style := phases().MinChildWidth(value.Rem(12)).Element().GetData("style-default")
	if style != "grid-template-columns:repeat(auto-fit, minmax(min(12rem, 100%), 1fr))" {
		t.Errorf("min child width: %q", style)
	}
}

func TestGapsAreUtilityStyles(t *testing.T) {
	style := phases().Gap(4).ColumnGap(6).RowGap(2).Element().GetData("style-default")
	for _, want := range []string{"gap:calc(var(--spacing) * 4)", "column-gap:calc(var(--spacing) * 6)", "row-gap:calc(var(--spacing) * 2)"} {
		if !strings.Contains(style, want) {
			t.Errorf("style %q lacks %q", style, want)
		}
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	all := strings.Join(recipe.CSS(theme.Default), "\n")
	for _, rule := range recipe.CSS(theme.Default) {
		assertValidCSS(t, rule)
	}
	if !strings.Contains(all, "display:grid") || !strings.Contains(all, "min-width") {
		t.Errorf("recipe CSS: %s", all)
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
