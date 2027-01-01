package card

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func plan() *RootComponent {
	return Root(
		Header(Title(element.Text("Team plan")), Description(element.Text("For up to ten people."))),
		Body(element.Text("Shared projects.")),
		Footer(element.Text("Upgrade")),
	)
}

func TestCardStacksItsPartsInAContentPart(t *testing.T) {
	html := plan().Element().Render()
	order := []string{`class="gomix-card"`, `data-part="content"`, `data-part="header"`, "<h3", `data-part="title"`, "<p", `data-part="description"`, `data-part="body"`, `data-part="footer"`}
	at := 0
	for _, want := range order {
		index := strings.Index(html[at:], want)
		if index < 0 {
			t.Fatalf("want %s after position %d in:\n%s", want, at, html)
		}
		at += index
	}
}

func TestMediaComesBeforeTheContent(t *testing.T) {
	html := Root(Body(element.Text("Body")), Media(element.Text("Picture"))).Element().Render()
	media, content := strings.Index(html, `data-part="media"`), strings.Index(html, `data-part="content"`)
	if media < 0 || content < 0 || media > content {
		t.Errorf("media is not placed before the content:\n%s", html)
	}
}

func TestTitleLevel(t *testing.T) {
	if html := Title(element.Text("Plan")).Level(2).Element().Render(); !strings.HasPrefix(html, "<h2") {
		t.Errorf("title level 2 renders %s", html)
	}
	if html := Title(element.Text("Plan")).Level(9).Element().Render(); !strings.HasPrefix(html, "<h3") {
		t.Errorf("an invalid level changed the title: %s", html)
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := plan().Variant(Elevated).Size(SizeLg).Orientation(ui.OrientationHorizontal).Element().Render()
	short := plan().VariantElevated().SizeLarge().OrientationHorizontal().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	for _, attribute := range []string{`data-variant="elevated"`, `data-size="lg"`, `data-orientation="horizontal"`} {
		if !strings.Contains(short, attribute) {
			t.Errorf("missing %s", attribute)
		}
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	assertValidRecipe(t, recipe.CSS(theme.Default))
	all := strings.Join(recipe.CSS(theme.Default), "\n")
	for _, want := range []string{".gomix-card__body", `.gomix-card[data-orientation="horizontal"]`, "box-shadow"} {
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
