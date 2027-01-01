package popover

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

func share() *RootComponent {
	return Root("share",
		Trigger(element.Text("Share")),
		Content(
			Arrow(),
			Header(Title(element.Text("Share this page")), Description(element.Text("Anyone with the link can view it."))),
			Body(element.Text("Link")),
			CloseTrigger(),
		),
	)
}

func TestTriggerTogglesTheNativePopover(t *testing.T) {
	html := share().Element().Render()
	for _, want := range []string{
		`popovertarget="share"`, `aria-haspopup="dialog"`, `aria-controls="share"`,
		` popover`, `role="dialog"`, `id="share"`,
		`aria-labelledby="share-title"`, `aria-describedby="share-description"`,
		`popovertargetaction="hide"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s in\n%s", want, html)
		}
	}
}

func TestContentIsAnchoredToTheTrigger(t *testing.T) {
	html := share().Element().Render()
	for _, want := range []string{`id="share-trigger"`, "anchor-name:--gomix-anchor-share-trigger", `data-placement="bottom"`, "$gomixAnchor(&#34;bottom&#34;, &#34;share-trigger&#34;)"} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s in\n%s", want, html)
		}
	}
}

func TestPlacementReplacesThePreviousOne(t *testing.T) {
	html := share().Placement(ui.PlacementTopEnd).Element().Render()
	if strings.Count(html, "position-area:") != 1 || !strings.Contains(html, "position-area:top span-left") {
		t.Errorf("placement not replaced:\n%s", html)
	}
	if !strings.Contains(html, `data-placement="top-end"`) {
		t.Errorf("placement attribute not updated:\n%s", html)
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := share().Size(SizeLg).Placement(ui.PlacementRightStart).Palette(ui.PaletteBlue).Element().Render()
	short := share().SizeLarge().PlacementRightStart().PaletteBlue().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	for _, attribute := range []string{`data-size="lg"`, `data-palette="blue"`, `data-placement="right-start"`} {
		if !strings.Contains(short, attribute) {
			t.Errorf("missing %s", attribute)
		}
	}
}

func TestManualPopoverIsNotLightDismissed(t *testing.T) {
	if html := share().Manual().Element().Render(); !strings.Contains(html, `popover="manual"`) {
		t.Errorf("not manual:\n%s", html)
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
	for _, want := range []string{".gomix-popover__arrow", "rotate:45deg", "[data-placement^=top]", "@starting-style"} {
		if !strings.Contains(all, want) {
			t.Errorf("recipe CSS lacks %s:\n%s", want, all)
		}
	}
}
