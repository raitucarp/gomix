package tour

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"

	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func onboarding() *RootComponent {
	return Root(
		Step("#search", Title(element.Text("Search")), Description(element.Text("Find any page."))),
		Step("#account", Title(element.Text("Your account")), Description(element.Text("Settings live here."))).Placement(PlacementLeft),
		Step("", Title(element.Text("All set"))),
	)
}

func TestEachStepIsALabelledDialogInAPopover(t *testing.T) {
	html := onboarding().Element().Render()
	for _, want := range []string{
		`role="dialog"`, `popover="manual"`, `aria-labelledby="gomix-tour-`, `aria-describedby="gomix-tour-`,
		"<h2", `aria-label="Skip tour"`, "Step 2 of 3", `data-placement="left"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s:\n%s", want, html)
		}
	}
	if strings.Count(html, `role="dialog"`) != 3 {
		t.Errorf("expected three steps:\n%s", html)
	}
}

func TestButtonsFollowTheStepsPlace(t *testing.T) {
	tour := onboarding()
	first, last := tour.steps[0].element.Render(), tour.steps[2].element.Render()
	if strings.Contains(first, ">Back<") || !strings.Contains(first, ">Next<") {
		t.Errorf("first step buttons wrong:\n%s", first)
	}
	if !strings.Contains(last, ">Back<") || !strings.Contains(last, ">Finish<") {
		t.Errorf("last step buttons wrong:\n%s", last)
	}
}

func TestSpotlightIsDecorative(t *testing.T) {
	html := onboarding().Element().Render()
	if !strings.Contains(html, `gomix-tour__spotlight" data-scope="tour" data-part="spotlight" popover="manual" aria-hidden="true"`) {
		t.Errorf("spotlight wrong:\n%s", html)
	}
}

func TestBehaviourCarriesTheStepsAndProgress(t *testing.T) {
	element := onboarding().StorageKey("onboarding").AutoStart().Element()
	want := `gomixTour({"steps":[{"target":"#search","placement":"bottom"},{"target":"#account","placement":"left"},{"placement":"bottom"}],"storageKey":"onboarding","autoStart":true})`
	if got := element.GetAttribute("x-data"); got != want {
		t.Errorf("x-data = %s\nwant      %s", got, want)
	}
	html := element.Render()
	for _, binding := range []string{`x-bind="step"`, `x-bind="previous"`, `x-bind="next"`, `x-bind="close"`} {
		if !strings.Contains(html, binding) {
			t.Errorf("missing %s:\n%s", binding, html)
		}
	}
}

func TestTriggerSendsTheStartCommand(t *testing.T) {
	tour := onboarding().Id("welcome")
	html := Trigger(tour, element.Text("Take the tour")).Element().Render()
	if !strings.Contains(html, `commandfor="welcome"`) || !strings.Contains(html, `command="--start"`) || !strings.Contains(html, `type="button"`) {
		t.Errorf("trigger does not address the tour:\n%s", html)
	}
	if tour.Element().GetAttribute("id") != "welcome" {
		t.Errorf("ID not set on the root")
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := onboarding().Size(SizeLg).Palette(ui.PaletteBlue).Element().Render()
	short := onboarding().SizeLarge().PaletteBlue().Element().Render()
	if long != short || !strings.Contains(short, `data-size="lg"`) || !strings.Contains(short, `data-palette="blue"`) {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	step := Step("#a").Placement(PlacementTopEnd).Element().Render()
	if shortcut := Step("#a").PlacementTopEnd().Element().Render(); shortcut != step {
		t.Errorf("placement shortcut differs:\n%s\n%s", step, shortcut)
	}
}

func TestScriptDefinesTheBehaviour(t *testing.T) {
	content, err := fs.ReadFile(scripts, "scripts/gomixTour.js")
	if err != nil {
		t.Fatal(err)
	}
	if err := behavior.CheckScript(scripts, tourData, contentBinding, previousBinding, nextBinding, closeBinding); err != nil {
		t.Error(err)
	}
	if !strings.Contains(string(content), `"`+startCommand+`"`) {
		t.Errorf("gomixTour.js does not listen for %s", startCommand)
	}
	bundle, err := behavior.Script()
	if err != nil || !strings.Contains(bundle, "gomixTour") {
		t.Errorf("bundle lacks gomixTour: %v", err)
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
	for _, want := range []string{".gomix-tour__spotlight", "outline-width:400rem", ":not(:popover-open)", `[data-importance=primary]`} {
		if !strings.Contains(all, want) {
			t.Errorf("recipe CSS lacks %s:\n%s", want, all)
		}
	}
}
