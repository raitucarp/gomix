package tooltip

import (
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func saveHint() *RootComponent {
	return Root("save-hint", Trigger(element.Text("Save")), Content(element.Text("Saves a draft")))
}

func TestLabelIsAHintPopoverDescribingTheTrigger(t *testing.T) {
	html := saveHint().Element().Render()
	for _, want := range []string{
		`popover="hint"`, `role="tooltip"`, `id="save-hint"`, `aria-describedby="save-hint"`,
		`x-data="gomixInterest({&#34;target&#34;:&#34;save-hint&#34;})"`,
		`data-placement="top"`, "anchor-name:--gomix-anchor-save-hint-trigger",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s in\n%s", want, html)
		}
	}
	if strings.Contains(html, "interestfor") {
		t.Error("tooltips use the interest behaviour, not interestfor, so any element can be a trigger")
	}
}

func TestDelaysAndDisabledReachTheBehaviour(t *testing.T) {
	html := saveHint().OpenDelay(700 * time.Millisecond).CloseDelay(50 * time.Millisecond).Disabled().Element().Render()
	for _, want := range []string{"openDelay&#34;:700", "closeDelay&#34;:50", "disabled&#34;:true"} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s in\n%s", want, html)
		}
	}
}

func TestShowArrowAddsOnePopoverArrow(t *testing.T) {
	html := saveHint().ShowArrow().ShowArrow().Element().Render()
	if strings.Count(html, `data-part="arrow"`) != 1 || !strings.Contains(html, `data-scope="popover"`) {
		t.Errorf("expected one popover arrow:\n%s", html)
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := saveHint().Placement(ui.PlacementBottomEnd).Element().Render()
	short := saveHint().PlacementBottomEnd().Element().Render()
	if long != short || !strings.Contains(short, `data-placement="bottom-end"`) {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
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
	for _, want := range []string{".gomix-tooltip__content", "@starting-style"} {
		if !strings.Contains(all, want) {
			t.Errorf("recipe CSS lacks %s:\n%s", want, all)
		}
	}
}
