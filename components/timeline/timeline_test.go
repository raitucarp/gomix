package timeline

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func shipping() *RootComponent {
	return Root(
		Item(Indicator(element.Text("1")), Content(Title(element.Text("Ordered")), Description(element.Text("Monday")))),
		Item(Indicator(), Content(Title(element.Text("Shipped")))).Before(Content(Description(element.Text("Tuesday")))),
	)
}

func TestTimelineIsAnOrderedList(t *testing.T) {
	html := shipping().Element().Render()
	order := []string{"<ol", `class="gomix-timeline"`, "<li", `data-part="connector"`, `aria-hidden="true"`, `data-part="separator"`, `data-part="indicator"`, ">1<", `data-part="content"`, `data-part="title"`, `data-part="description"`}
	at := 0
	for _, want := range order {
		index := strings.Index(html[at:], want)
		if index < 0 {
			t.Fatalf("want %s after position %d in:\n%s", want, at, html)
		}
		at += index
	}
	if strings.Count(html, "<li") != 2 {
		t.Errorf("want two items:\n%s", html)
	}
}

func TestBeforeMarksTheItemAndItsContent(t *testing.T) {
	html := shipping().Element().Render()
	if strings.Count(html, "data-before") != 2 {
		t.Errorf("content before the line is not marked:\n%s", html)
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := shipping().Variant(Outline).Size(SizeXl).Palette(ui.PaletteGreen).Alternating().ShowLastSeparator().Element().Render()
	short := shipping().VariantOutline().SizeExtraLarge().PaletteGreen().Alternating().ShowLastSeparator().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	for _, attribute := range []string{`data-variant="outline"`, `data-size="xl"`, `data-palette="green"`, `data-alternating="true"`, `data-show-last-separator="true"`} {
		if !strings.Contains(short, attribute) {
			t.Errorf("missing %s", attribute)
		}
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	assertValidRecipe(t, recipe.CSS(theme.Default))
	all := strings.Join(recipe.CSS(theme.Default), "\n")
	for _, want := range []string{".gomix-timeline__separator", "last-child", `[data-alternating="true"]`, "nth-child(even)"} {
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
