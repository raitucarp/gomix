package toggle_tip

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

var expectedCSS = []string{".gomix-toggle-tip__content", `[data-size="lg"]`}

func storageTip() *RootComponent {
	return Root("storage-tip", Trigger(), Content(element.Text("Storage is shared by all your devices.")))
}

func TestButtonTogglesTheTipPopover(t *testing.T) {
	html := storageTip().Element().Render()
	for _, want := range []string{
		`popovertarget="storage-tip"`, `aria-controls="storage-tip"`, `aria-label="More information"`,
		`data-glyph="info"`, ` popover`, `role="status"`, `id="storage-tip"`,
		`data-placement="bottom"`, "anchor-name:--gomix-anchor-storage-tip-trigger",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s in\n%s", want, html)
		}
	}
}

func TestTriggerWithChildrenKeepsThem(t *testing.T) {
	html := Root("tip", Trigger(element.Text("Why?")).Label("Why is this needed?"), Content(element.Text("Because."))).Element().Render()
	if strings.Contains(html, "data-glyph") || !strings.Contains(html, `aria-label="Why is this needed?"`) {
		t.Errorf("custom trigger not kept:\n%s", html)
	}
}

func TestShowArrowAddsOnePopoverArrow(t *testing.T) {
	html := storageTip().ShowArrow().ShowArrow().Element().Render()
	if strings.Count(html, `data-part="arrow"`) != 1 {
		t.Errorf("expected one arrow:\n%s", html)
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := storageTip().Size(SizeLg).Placement(ui.PlacementRight).Palette(ui.PaletteBlue).Element().Render()
	short := storageTip().SizeLarge().PlacementRight().PaletteBlue().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	for _, attribute := range []string{`data-size="lg"`, `data-placement="right"`, `data-palette="blue"`} {
		if !strings.Contains(short, attribute) {
			t.Errorf("missing %s", attribute)
		}
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	empty := regexp.MustCompile(`[{;][a-z-]+:\s*[;}]`)
	for _, rule := range recipe.CSS(theme.Default) {
		if empty.MatchString(rule) {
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
	all := strings.Join(recipe.CSS(theme.Default), "\n")
	for _, want := range expectedCSS {
		if !strings.Contains(all, want) {
			t.Errorf("recipe CSS lacks %s:\n%s", want, all)
		}
	}
}
