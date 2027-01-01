package table

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func orders() *RootComponent {
	return Root(
		Caption(element.Text("Orders")),
		Header(Row(ColumnHeader(element.Text("Order")), ColumnHeader(element.Text("Total")).Numeric().Sort(SortDescending))),
		Body(
			Row(Cell(element.Text("#1042")), Cell(element.Text("$42.00")).Numeric()),
			Row(Cell(element.Text("#1043")), Cell(element.Text("$7.50")).Numeric()).Selected(),
		),
		Footer(Row(Cell(element.Text("Total")), Cell(element.Text("$49.50")).Numeric())),
	)
}

func TestTableUsesNativeTableElements(t *testing.T) {
	html := orders().Element().Render()
	order := []string{"<table", `class="gomix-table"`, "<caption", "<thead", "<tr", "<th", `scope="col"`, "<tbody", "<td", "<tfoot"}
	at := 0
	for _, want := range order {
		index := strings.Index(html[at:], want)
		if index < 0 {
			t.Fatalf("want %s after position %d in:\n%s", want, at, html)
		}
		at += index
	}
	for _, want := range []string{`aria-sort="descending"`, "data-numeric", `aria-selected="true"`} {
		if !strings.Contains(html, want) {
			t.Errorf("table lacks %s:\n%s", want, html)
		}
	}
}

func TestHeadersAndCellsTakeAlignmentAndSpan(t *testing.T) {
	html := Row(ColumnHeader(element.Text("Name")).RowHeader().Align(AlignCenter), Cell(element.Text("x")).AlignEnd().Span(2)).Element().Render()
	for _, want := range []string{`scope="row"`, `data-align="center"`, `data-align="end"`, `colspan="2"`} {
		if !strings.Contains(html, want) {
			t.Errorf("row lacks %s:\n%s", want, html)
		}
	}
}

func TestScrollAreaIsAFocusableNamedRegion(t *testing.T) {
	html := ScrollArea(orders()).Label("Orders").Element().Render()
	for _, want := range []string{`data-part="scroll-area"`, `role="region"`, `tabindex="0"`, `aria-label="Orders"`, "<table"} {
		if !strings.Contains(html, want) {
			t.Errorf("scroll area lacks %s:\n%s", want, html)
		}
	}
}

func TestCaptionTop(t *testing.T) {
	if html := Caption(element.Text("Orders")).Top().Element().Render(); !strings.Contains(html, `data-placement="top"`) {
		t.Errorf("caption not placed on top:\n%s", html)
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := orders().Variant(Outline).Size(SizeSm).Striped().Interactive().StickyHeader().ColumnBorder().Element().Render()
	short := orders().VariantOutline().SizeSmall().Striped().Interactive().StickyHeader().ColumnBorder().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	for _, attribute := range []string{`data-variant="outline"`, `data-size="sm"`, `data-striped="true"`, `data-interactive="true"`, `data-sticky-header="true"`, `data-column-border="true"`} {
		if !strings.Contains(short, attribute) {
			t.Errorf("missing %s", attribute)
		}
	}
	if Cell(element.Text("1")).Align(AlignEnd).Element().Render() != Cell(element.Text("1")).AlignEnd().Element().Render() {
		t.Error("cell alignment shortcut differs")
	}
	if ColumnHeader(element.Text("1")).Sort(SortAscending).Element().Render() != ColumnHeader(element.Text("1")).SortAscending().Element().Render() {
		t.Error("sort shortcut differs")
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	assertValidRecipe(t, recipe.CSS(theme.Default))
	all := strings.Join(recipe.CSS(theme.Default), "\n")
	for _, want := range []string{".gomix-table__cell", `[data-striped="true"]`, "nth-child(odd)", "position:sticky", "box-shadow"} {
		if !strings.Contains(all, want) {
			t.Errorf("recipe CSS lacks %s:\n%s", want, all)
		}
	}
}

// assertValidRecipe fails the test if a rule does not parse as CSS or has a
// declaration without a value.
func assertValidRecipe(t *testing.T, rules []string) {
	t.Helper()
	for _, rule := range rules {
		lexer := css.NewParser(parse.NewInputString(rule), false)
		for {
			grammar, _, data := lexer.Next()
			if grammar == css.ErrorGrammar {
				if err := lexer.Err(); err != nil && err.Error() != "EOF" {
					t.Errorf("invalid CSS %q: %v", rule, err)
				}
				break
			}
			if grammar == css.DeclarationGrammar && len(lexer.Values()) == 0 {
				t.Errorf("empty declaration %s in %q", data, rule)
			}
		}
	}
}
