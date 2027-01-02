package scroll_area

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func notes() *RootComponent {
	return Root(element.Text("Version 2.4 adds dark mode."))
}

func TestScrollAreaIsFocusableAndHoldsItsContent(t *testing.T) {
	html := notes().Element().Render()
	for _, want := range []string{`class="gomix-scroll-area"`, `tabindex="0"`, `data-part="content"`, `data-axis="vertical"`, `data-variant="hover"`, `data-size="sm"`, "dark mode"} {
		if !strings.Contains(html, want) {
			t.Errorf("scroll area lacks %s:\n%s", want, html)
		}
	}
	if strings.Contains(html, `role="region"`) {
		t.Errorf("an unnamed area must not be a region:\n%s", html)
	}
}

func TestLabelMakesARegion(t *testing.T) {
	html := notes().Label("Release notes").Element().Render()
	if !strings.Contains(html, `role="region"`) || !strings.Contains(html, `aria-label="Release notes"`) {
		t.Errorf("labelled area:\n%s", html)
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := notes().VariantAlways().SizeMd().AxisHorizontal().Element().Render()
	short := notes().VariantAlways().SizeMedium().AxisHorizontal().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	for _, attribute := range []string{`data-variant="always"`, `data-size="md"`, `data-axis="horizontal"`} {
		if !strings.Contains(short, attribute) {
			t.Errorf("missing %s in %s", attribute, short)
		}
	}
}

func TestHeightsAreUtilityStyles(t *testing.T) {
	style := notes().Height(40).MaxHeight(64).ContainOverscroll().Element().GetData("style-default")
	for _, want := range []string{"height:calc(var(--spacing) * 40)", "max-height:calc(var(--spacing) * 64)", "overscroll-behavior:contain"} {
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
	for _, want := range []string{"scrollbar-gutter:stable", "scrollbar-width:thin", "--scrollbar-thumb:var(--gomix-edge-strong)", "scrollbar-color:var(--scrollbar-thumb, currentColor) var(--scrollbar-track, transparent)", "scrollbar-color:transparent transparent", "overflow-y:auto", ":hover"} {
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
