package container

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func notes() *RootComponent {
	return Root(element.Text("Release notes"))
}

func TestContainerDefaultsToTheExtraLargeSize(t *testing.T) {
	html := notes().Element().Render()
	for _, want := range []string{`class="gomix-container"`, `data-size="xl"`, "Release notes"} {
		if !strings.Contains(html, want) {
			t.Errorf("container lacks %s:\n%s", want, html)
		}
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := notes().Size(SizeMd).Element().Render()
	short := notes().SizeMedium().Element().Render()
	if long != short || !strings.Contains(short, `data-size="md"`) {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
}

func TestFluidAndCenterContentSetTheirAttributes(t *testing.T) {
	html := notes().Fluid().CenterContent().Element().Render()
	for _, want := range []string{`data-fluid="true"`, `data-center-content="true"`} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s in %s", want, html)
		}
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	all := strings.Join(recipe.CSS(theme.Default), "\n")
	for _, rule := range recipe.CSS(theme.Default) {
		assertValidCSS(t, rule)
	}
	for _, want := range []string{"max-width:90rem", "max-width:none", "margin-inline:auto", "@media"} {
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
