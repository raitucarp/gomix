package grid

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"github.com/raitucarp/gomix/value"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func layout() *RootComponent {
	return Root(
		Item(element.Text("Header")).ColumnSpanFull(),
		Item(element.Text("Sidebar")),
		Item(element.Text("Content")).ColumnSpan(2),
	)
}

func TestGridHoldsItsItems(t *testing.T) {
	html := layout().Element().Render()
	for _, want := range []string{`class="gomix-grid"`, `data-part="item"`, "Header", "Content"} {
		if !strings.Contains(html, want) {
			t.Errorf("grid lacks %s:\n%s", want, html)
		}
	}
}

func TestTracksAndGapsAreUtilityStyles(t *testing.T) {
	style := layout().Columns(3).Rows(2).Gap(4).ColumnGap(6).RowGap(2).Element().GetData("style-default")
	for _, want := range []string{
		"grid-template-columns:repeat(3, minmax(0, 1fr))", "grid-template-rows:repeat(2, minmax(0, 1fr))",
		"gap:calc(var(--spacing) * 4)", "column-gap:calc(var(--spacing) * 6)", "row-gap:calc(var(--spacing) * 2)",
	} {
		if !strings.Contains(style, want) {
			t.Errorf("style %q lacks %q", style, want)
		}
	}
	if style := Root().TemplateColumns(value.Literal("200px 1fr")).Element().GetData("style-default"); style != "grid-template-columns:200px 1fr" {
		t.Errorf("template columns: %q", style)
	}
}

func TestItemsSpanAndStart(t *testing.T) {
	style := Item().ColumnSpan(2).RowSpan(3).ColumnStart(1).ColumnEnd(4).RowStart(2).RowEnd(5).Element().GetData("style-default")
	for _, want := range []string{"grid-column:span 2 / span 2", "grid-row:span 3 / span 3", "grid-column-start:1", "grid-column-end:4", "grid-row-start:2", "grid-row-end:5"} {
		if !strings.Contains(style, want) {
			t.Errorf("style %q lacks %q", style, want)
		}
	}
	if style := Item().ColumnSpanFull().RowSpanFull().Element().GetData("style-default"); !strings.Contains(style, "grid-column:1 / -1") || !strings.Contains(style, "grid-row:1 / -1") {
		t.Errorf("full spans: %q", style)
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := layout().AutoFlow(AutoFlowColumnDense).Align(AlignCenter).Element().Render()
	short := layout().AutoFlowColumnDense().AlignCenter().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	for _, attribute := range []string{`data-auto-flow="column-dense"`, `data-align="center"`} {
		if !strings.Contains(short, attribute) {
			t.Errorf("missing %s in %s", attribute, short)
		}
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	all := strings.Join(recipe.CSS(theme.Default), "\n")
	for _, rule := range recipe.CSS(theme.Default) {
		assertValidCSS(t, rule)
	}
	for _, want := range []string{".gomix-grid{display:grid", "grid-auto-flow:column dense", "display:inline-grid"} {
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
