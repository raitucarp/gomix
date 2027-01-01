package collapsible

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"github.com/raitucarp/gomix/value"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func changelog() *RootComponent {
	return Root(
		Trigger(element.Text("Changelog"), Indicator()),
		Content(element.Text("Version 2.1 adds dark mode.")),
	)
}

func TestRendersDetailsWithSummaryFirst(t *testing.T) {
	html := changelog().Element().Render()
	if !strings.HasPrefix(html, "<details") || !strings.Contains(html, "<summary") {
		t.Fatalf("collapsible is not a details element:\n%s", html)
	}
	if strings.Index(html, "<summary") > strings.Index(html, "Version 2.1") {
		t.Errorf("summary must come before the content:\n%s", html)
	}
	for _, want := range []string{`class="gomix-collapsible"`, "gomix-collapsible__trigger", "gomix-collapsible__content", "gomix-collapsible__indicator", `aria-hidden="true"`} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s:\n%s", want, html)
		}
	}
	if strings.Contains(html, " open") {
		t.Errorf("collapsible must start closed:\n%s", html)
	}
}

func TestDefaultOpenOpensTheDetails(t *testing.T) {
	if html := changelog().DefaultOpen().Element().Render(); !strings.Contains(html, " open") {
		t.Errorf("DefaultOpen did not open the details:\n%s", html)
	}
}

func TestDisabledTriggerLeavesTheFocusOrder(t *testing.T) {
	html := changelog().Disabled().Element().Render()
	for _, want := range []string{"data-disabled", `aria-disabled="true"`, `tabindex="-1"`} {
		if !strings.Contains(html, want) {
			t.Errorf("disabled collapsible lacks %s:\n%s", want, html)
		}
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := changelog().Palette(ui.PaletteBlue).Element().Render()
	short := changelog().PaletteBlue().Element().Render()
	if long != short || !strings.Contains(short, `data-palette="blue"`) {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
}

func TestCollapsedHeightKeepsThePreviewVisible(t *testing.T) {
	element := changelog().CollapsedHeight(value.Rem(4)).Element()
	if !strings.Contains(element.Render(), "data-has-collapsed-size") {
		t.Errorf("collapsed height not marked:\n%s", element.Render())
	}
	style := components.ExtractCSS(components.Component(element))
	for _, want := range []string{"::details-content", "content-visibility:visible", "height:4rem", ":not([open])"} {
		if !strings.Contains(style, want) {
			t.Errorf("collapsed height style lacks %s: %s", want, style)
		}
	}
}

func TestRecipeAnimatesTheDetailsContent(t *testing.T) {
	all := strings.Join(recipe.CSS(theme.Default), "\n")
	for _, want := range []string{"interpolate-size:allow-keywords", "::details-content", "transition-behavior:allow-discrete", "height:auto", "prefers-reduced-motion"} {
		if !strings.Contains(all, want) {
			t.Errorf("recipe CSS lacks %s:\n%s", want, all)
		}
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	for _, rule := range recipe.CSS(theme.Default) {
		if strings.Contains(rule, ":;") || strings.Contains(rule, ": ;") {
			t.Errorf("empty declaration in %q", rule)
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
}
