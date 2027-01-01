package hover_card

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

var expectedCSS = []string{".gomix-hover-card__content", `[data-size="sm"]`, "@starting-style"}

func profile() *RootComponent {
	return Root("ada", Trigger("/people/ada", element.Text("@ada")), Content(Arrow(), element.Text("Ada Lovelace")))
}

func TestLinkShowsTheCardThroughInterestInvokers(t *testing.T) {
	html := profile().Element().Render()
	for _, want := range []string{
		`<a href="/people/ada"`, `interestfor="ada"`, `aria-details="ada"`,
		`popover="hint"`, `id="ada"`,
		`gomixInterest({&#34;target&#34;:&#34;ada&#34;,&#34;openDelay&#34;:600,&#34;closeDelay&#34;:300,&#34;native&#34;:true})`,
		`data-placement="bottom"`, `data-scope="popover" data-part="arrow"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s in\n%s", want, html)
		}
	}
}

func TestDelaysAndDisabled(t *testing.T) {
	html := profile().OpenDelay(time.Second).CloseDelay(0).Element().Render()
	if !strings.Contains(html, "openDelay&#34;:1000") || strings.Contains(html, "closeDelay") {
		t.Errorf("delays not passed on:\n%s", html)
	}
	disabled := profile().Disabled().Element().Render()
	if strings.Contains(disabled, "interestfor") || !strings.Contains(disabled, "disabled&#34;:true") {
		t.Errorf("disabled card still shows:\n%s", disabled)
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := profile().Size(SizeSm).Placement(ui.PlacementTopStart).Palette(ui.PalettePurple).Element().Render()
	short := profile().SizeSmall().PlacementTopStart().PalettePurple().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	for _, attribute := range []string{`data-size="sm"`, `data-placement="top-start"`, `data-palette="purple"`} {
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
