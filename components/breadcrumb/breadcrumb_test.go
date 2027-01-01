package breadcrumb

import (
	"regexp"
	"strings"
	"testing"

	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func trail() *RootComponent {
	return Root(
		Link("/", element.Text("Home")),
		Link("/docs", element.Text("Docs")),
		Link("/docs/components", element.Text("Components")),
		CurrentLink(element.Text("Breadcrumb")),
	)
}

func TestRendersANavigationLandmarkWithAnOrderedList(t *testing.T) {
	html := trail().Element().Render()
	for _, want := range []string{`<nav`, `aria-label="Breadcrumb"`, `<ol`, `href="/docs"`, `aria-current="page"`} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s:\n%s", want, html)
		}
	}
	if strings.Count(html, `<li class="gomix-breadcrumb__item"`) != 4 {
		t.Errorf("expected four items:\n%s", html)
	}
}

func TestSeparatorsSitBetweenItemsAndAreHidden(t *testing.T) {
	html := trail().Element().Render()
	if got := strings.Count(html, "gomix-breadcrumb__separator"); got != 3 {
		t.Errorf("%d separators, want 3:\n%s", got, html)
	}
	if !strings.Contains(html, `role="presentation" aria-hidden="true"`) {
		t.Errorf("separators are exposed:\n%s", html)
	}
	if last := html[strings.LastIndex(html, "<li"):]; strings.Contains(last, "separator") {
		t.Errorf("trail ends with a separator:\n%s", html)
	}
}

func TestCustomSeparatorIsDrawnEachTime(t *testing.T) {
	html := trail().Separator(element.Text("/")).Element().Render()
	if strings.Count(html, ">/</li>") != 3 || strings.Contains(html, `data-glyph="chevron-right"`) {
		t.Errorf("custom separator not drawn three times:\n%s", html)
	}
}

func TestMaxItemsFoldsTheMiddleIntoAnEllipsis(t *testing.T) {
	html := trail().MaxItems(3).Element().Render()
	for _, want := range []string{"Home", "gomix-breadcrumb__ellipsis", "Components", "Breadcrumb"} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s:\n%s", want, html)
		}
	}
	if strings.Contains(html, ">Docs<") {
		t.Errorf("folded item still shown:\n%s", html)
	}
	if got := strings.Count(html, "gomix-breadcrumb__separator"); got != 3 {
		t.Errorf("%d separators, want 3:\n%s", got, html)
	}
	if html := trail().MaxItems(10).Element().Render(); strings.Contains(html, "ellipsis") {
		t.Errorf("short trail folded:\n%s", html)
	}
}

func TestLabelNamesTheLandmark(t *testing.T) {
	if html := trail().Label("You are here").Element().Render(); !strings.Contains(html, `aria-label="You are here"`) {
		t.Errorf("label not set:\n%s", html)
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := trail().Variant(Underlined).Size(SizeLg).Palette(ui.PaletteBlue).Element().Render()
	short := trail().VariantUnderlined().SizeLarge().PaletteBlue().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	for _, attribute := range []string{`data-variant="underline"`, `data-size="lg"`, `data-palette="blue"`} {
		if !strings.Contains(short, attribute) {
			t.Errorf("missing %s", attribute)
		}
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	for _, rule := range recipe.CSS(theme.Default) {
		if regexp.MustCompile(`[:;{]\s*;|:\s*}`).MatchString(rule) || strings.Contains(rule, "pxpx") {
			t.Errorf("empty or broken declaration in %q", rule)
		}
		lexer := css.NewParser(parse.NewInputString(rule), false)
		for {
			grammar, _, _ := lexer.Next()
			if grammar == css.ErrorGrammar {
				if err := lexer.Err(); err != nil && err.Error() != "EOF" {
					t.Errorf("invalid CSS %q: %v", rule, err)
				}
				break
			}
		}
	}
	all := strings.Join(recipe.CSS(theme.Default), "\n")
	for _, want := range []string{".gomix-breadcrumb__link", `[data-variant="underline"]`, "text-decoration-line:underline"} {
		if !strings.Contains(all, want) {
			t.Errorf("recipe CSS lacks %s:\n%s", want, all)
		}
	}
}
