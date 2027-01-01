package drawer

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

var expectedCSS = []string{".gomix-drawer__positioner", "::backdrop", "@starting-style", `[data-placement="start"]`}

func filters() *RootComponent {
	return Root("filters",
		Trigger(element.Text("Filters")),
		DrawerBackdrop(),
		Content(
			Header(Title(element.Text("Filters")), Description(element.Text("Narrow the results."))),
			Body(element.Text("Colour")),
			Footer(ActionTrigger(element.Text("Reset")), ActionTrigger(element.Text("Apply")).VariantSolid()),
			CloseTrigger(),
		),
	)
}

func TestTriggerOpensTheDialogElement(t *testing.T) {
	html := filters().Element().Render()
	for _, want := range []string{
		`<dialog`, `id="filters"`, `commandfor="filters" command="show-modal"`,
		`aria-labelledby="filters-title"`, `aria-describedby="filters-description"`,
		`closedby="any"`, "gomixModal", "data-backdrop",
		`data-placement="end"`, `data-size="xs"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s in\n%s", want, html)
		}
	}
	if strings.Count(html, `command="close"`) != 3 {
		t.Errorf("close and action triggers must close the drawer:\n%s", html)
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := filters().Placement(PlacementStart).Size(SizeLg).Palette(ui.PaletteGreen).Element().Render()
	short := filters().PlacementStart().SizeLarge().PaletteGreen().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	for _, attribute := range []string{`data-placement="start"`, `data-size="lg"`, `data-palette="green"`} {
		if !strings.Contains(short, attribute) {
			t.Errorf("missing %s", attribute)
		}
	}
}

func TestPreventLightDismiss(t *testing.T) {
	if html := filters().PreventLightDismiss().DefaultOpen().Element().Render(); !strings.Contains(html, `closedby="closerequest"`) || !strings.Contains(html, "open&#34;:true") {
		t.Errorf("options not applied:\n%s", html)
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
