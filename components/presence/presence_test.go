package presence

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func TestContentShowsWithAlpineStateAndClassTransitions(t *testing.T) {
	html := Root("open", element.Text("Saved")).Element().Render()
	for _, want := range []string{
		`x-show="open"`, `x-bind:data-state="$gomixState(open)"`, `data-state="closed"`, "x-cloak",
		`x-transition:enter="gomix-presence__enter"`, `x-transition:enter-start="gomix-presence__away"`,
		`x-transition:enter-end="gomix-presence__here"`, `x-transition:leave="gomix-presence__leave"`,
		`x-transition:leave-start="gomix-presence__here"`, `x-transition:leave-end="gomix-presence__away"`,
		`data-animation="fade"`, `data-speed="normal"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s:\n%s", want, html)
		}
	}
}

func TestPresentShowsTheContentBeforeAlpineStarts(t *testing.T) {
	html := Root("open", element.Text("Saved")).Present().Element().Render()
	if !strings.Contains(html, `data-state="open"`) || strings.Contains(html, "x-cloak") {
		t.Errorf("present content should not be cloaked:\n%s", html)
	}
}

func TestElementAttachesTheTransitionOnce(t *testing.T) {
	presence := Root("open", element.Text("Saved"))
	first := presence.Element().Render()
	if second := presence.Element().Render(); first != second {
		t.Errorf("rendering twice changed the element:\n%s\n%s", first, second)
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := Root("open").Animation(AnimationSlideFromStart).Speed(SpeedSlow).Element().Render()
	short := Root("open").AnimationSlideFromStart().SpeedSlow().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	if !strings.Contains(short, `data-animation="slide-from-start"`) || !strings.Contains(short, `data-speed="slow"`) {
		t.Errorf("missing variant attributes:\n%s", short)
	}
}

func TestReducedMotionTurnsTransitionsOff(t *testing.T) {
	all := strings.Join(recipe.CSS(theme.Default), "\n")
	for _, want := range []string{"prefers-reduced-motion: reduce", "transition-property:none", "inset-inline-start", `[data-animation="scale"]`} {
		if !strings.Contains(all, want) {
			t.Errorf("recipe CSS lacks %s:\n%s", want, all)
		}
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	for _, rule := range recipe.CSS(theme.Default) {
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
				break
			}
		}
	}
}
