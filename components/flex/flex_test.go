package flex

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func toolbar() *RootComponent {
	return Root(element.Text("Inbox"), element.Text("12 unread"))
}

func TestFlexHoldsItsChildren(t *testing.T) {
	html := toolbar().Element().Render()
	for _, want := range []string{`class="gomix-flex"`, `data-scope="flex"`, "Inbox", "12 unread"} {
		if !strings.Contains(html, want) {
			t.Errorf("flex lacks %s:\n%s", want, html)
		}
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := toolbar().Direction(DirectionColumn).Align(AlignCenter).Justify(Between).Element().Render()
	short := toolbar().DirectionColumn().AlignCenter().JustifyBetween().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	for _, attribute := range []string{`data-direction="column"`, `data-align="center"`, `data-justify="between"`} {
		if !strings.Contains(short, attribute) {
			t.Errorf("missing %s in %s", attribute, short)
		}
	}
}

func TestWrapAndInlineSetTheirAttributes(t *testing.T) {
	html := toolbar().Wrap().Inline().Element().Render()
	for _, want := range []string{`data-wrap="wrap"`, `data-inline="true"`} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s in %s", want, html)
		}
	}
	if html := toolbar().WrapReverse().Element().Render(); !strings.Contains(html, `data-wrap="wrap-reverse"`) {
		t.Errorf("WrapReverse does not reverse: %s", html)
	}
}

func TestGapsAreUtilityStyles(t *testing.T) {
	style := toolbar().Gap(4).ColumnGap(6).RowGap(2).Element().GetData("style-default")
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
	for _, want := range []string{".gomix-flex{display:flex", `[data-justify="between"]`, "justify-content:space-between", "flex-wrap:wrap", "display:inline-flex"} {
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
