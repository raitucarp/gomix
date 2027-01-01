package stack

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func steps() *RootComponent {
	return Root(element.Text("Placed"), element.Text("Shipped"), element.Text("Delivered"))
}

func TestStackIsAColumnByDefault(t *testing.T) {
	html := steps().Element().Render()
	for _, want := range []string{`class="gomix-stack"`, `data-direction="column"`, "Placed", "Delivered"} {
		if !strings.Contains(html, want) {
			t.Errorf("stack lacks %s:\n%s", want, html)
		}
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := steps().Direction(DirectionRow).Align(AlignCenter).Justify(Between).Element().Render()
	short := steps().DirectionRow().AlignCenter().JustifyBetween().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	for _, attribute := range []string{`data-direction="row"`, `data-align="center"`, `data-justify="between"`} {
		if !strings.Contains(short, attribute) {
			t.Errorf("missing %s in %s", attribute, short)
		}
	}
}

func TestSeparatorGoesBetweenEachPairOfChildren(t *testing.T) {
	html := steps().Separator().Element().Render()
	if count := strings.Count(html, "<hr"); count != 2 {
		t.Fatalf("expected 2 separators, got %d:\n%s", count, html)
	}
	if !strings.Contains(html, `Placed<hr`) || !strings.Contains(html, `Delivered</div>`) {
		t.Errorf("separators are not between the children:\n%s", html)
	}
	if html := steps().Separator().Separator().Element().Render(); strings.Count(html, "<hr") != 2 {
		t.Errorf("Separator twice adds lines twice:\n%s", html)
	}
}

func TestSeparatorsOfARowAreVertical(t *testing.T) {
	before := steps().DirectionRow().Separator().Element().Render()
	after := steps().Separator().DirectionRow().Element().Render()
	if before != after {
		t.Errorf("the order of Direction and Separator matters:\n%s\n%s", before, after)
	}
	if strings.Count(before, `aria-orientation="vertical"`) != 2 {
		t.Errorf("row separators are not vertical:\n%s", before)
	}
	if column := steps().Separator().Element().Render(); strings.Contains(column, "aria-orientation") {
		t.Errorf("column separators should be horizontal hr defaults:\n%s", column)
	}
}

func TestGapIsAUtilityStyle(t *testing.T) {
	if style := steps().Gap(6).Element().GetData("style-default"); !strings.Contains(style, "gap:calc(var(--spacing) * 6)") {
		t.Errorf("gap missing from %q", style)
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	all := strings.Join(recipe.CSS(theme.Default), "\n")
	for _, rule := range recipe.CSS(theme.Default) {
		assertValidCSS(t, rule)
	}
	for _, want := range []string{"flex-direction:column", ".gomix-stack__separator", "border-inline-start-width"} {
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
