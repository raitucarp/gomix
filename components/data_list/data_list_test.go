package data_list

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func order() *RootComponent {
	return Root(
		Item(ItemLabel(element.Text("Status")), ItemValue(element.Text("Shipped"))),
		Item(ItemLabel(element.Text("Total")), ItemValue(element.Text("$42.00"))),
	)
}

func TestDataListIsADescriptionList(t *testing.T) {
	html := order().Element().Render()
	for _, want := range []string{"<dl", `class="gomix-data-list"`, "<div", `data-part="item"`, "<dt", ">Status</dt>", "<dd", ">Shipped</dd>"} {
		if !strings.Contains(html, want) {
			t.Errorf("data list lacks %s:\n%s", want, html)
		}
	}
	if strings.Count(html, "<dt") != 2 || strings.Count(html, "<dd") != 2 {
		t.Errorf("want two labels and two values:\n%s", html)
	}
}

func TestItemTakesSeveralValues(t *testing.T) {
	html := Item(ItemLabel(element.Text("Authors")), ItemValue(element.Text("Ada")), ItemValue(element.Text("Alan"))).Element().Render()
	if strings.Count(html, "<dd") != 2 {
		t.Errorf("want two values:\n%s", html)
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := order().Variant(Bold).Size(SizeLg).Orientation(ui.OrientationHorizontal).Divided().Element().Render()
	short := order().VariantBold().SizeLarge().OrientationHorizontal().Divided().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	for _, attribute := range []string{`data-variant="bold"`, `data-size="lg"`, `data-orientation="horizontal"`, `data-divided="true"`} {
		if !strings.Contains(short, attribute) {
			t.Errorf("missing %s", attribute)
		}
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	assertValidRecipe(t, recipe.CSS(theme.Default))
	all := strings.Join(recipe.CSS(theme.Default), "\n")
	for _, want := range []string{".gomix-data-list__item-label", `[data-orientation="horizontal"]`, `[data-divided="true"][data-size="md"]`} {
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
