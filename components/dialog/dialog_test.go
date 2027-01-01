package dialog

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

func rename() *RootComponent {
	return Root("rename",
		Trigger(element.Text("Rename")),
		DialogBackdrop(),
		Content(
			Header(Title(element.Text("Rename file")), Description(element.Text("Choose a new name."))),
			Body(element.Text("Name")),
			Footer(ActionTrigger(element.Text("Cancel")), ActionTrigger(element.Text("Save")).VariantSolid().Value("save")),
			CloseTrigger(),
		),
	)
}

func TestTriggerOpensTheDialogElementWithAnInvokerCommand(t *testing.T) {
	html := rename().Element().Render()
	for _, want := range []string{
		`<dialog`, `id="rename"`,
		`commandfor="rename" command="show-modal"`,
		`aria-haspopup="dialog"`,
		`aria-labelledby="rename-title"`, `id="rename-title"`,
		`aria-describedby="rename-description"`, `id="rename-description"`,
		`closedby="any"`,
		`x-data="gomixModal({&#34;lightDismiss&#34;:true,&#34;preventScroll&#34;:true})"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s in\n%s", want, html)
		}
	}
	if strings.Count(html, `command="close"`) != 3 {
		t.Errorf("the close trigger and both actions must close the dialog:\n%s", html)
	}
	if !strings.Contains(html, `value="save"`) {
		t.Error("action value missing")
	}
}

func TestBackdropDimsTheDialogElementInsteadOfRendering(t *testing.T) {
	html := rename().Element().Render()
	if !strings.Contains(html, "data-backdrop") || strings.Contains(html, `data-part="backdrop"`) {
		t.Errorf("backdrop not drawn on the dialog element:\n%s", html)
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := rename().Size(SizeLg).Placement(PlacementCenter).ScrollBehavior(ScrollBehaviorOutside).Palette(ui.PaletteRed).Element().Render()
	short := rename().SizeLarge().PlacementCenter().ScrollBehaviorOutside().PaletteRed().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	for _, attribute := range []string{`data-size="lg"`, `data-placement="center"`, `data-scroll-behavior="outside"`, `data-palette="red"`, `preventScroll&#34;:false`} {
		if !strings.Contains(short, attribute) {
			t.Errorf("missing %s", attribute)
		}
	}
}

func TestAlertDialogIsNotLightDismissed(t *testing.T) {
	html := rename().Alert().Element().Render()
	for _, want := range []string{`role="alertdialog"`, `closedby="closerequest"`, `lightDismiss&#34;:false`} {
		if !strings.Contains(html, want) {
			t.Errorf("alert dialog lacks %s:\n%s", want, html)
		}
	}
}

func TestDefaultOpenOpensOnLoad(t *testing.T) {
	if html := rename().DefaultOpen().Element().Render(); !strings.Contains(html, `open&#34;:true`) {
		t.Errorf("not opened on load:\n%s", html)
	}
}

func TestNestedDialogKeepsItsOwnTriggers(t *testing.T) {
	html := Root("outer",
		Trigger(element.Text("Open")),
		Content(Body(Root("inner", Trigger(element.Text("More")), Content(Body(element.Text("Inner")))))),
	).Element().Render()
	if strings.Count(html, `commandfor="outer"`) != 1 || strings.Count(html, `commandfor="inner"`) != 1 {
		t.Errorf("nested dialog triggers are mixed up:\n%s", html)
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
	for _, want := range []string{".gomix-dialog__positioner", "::backdrop", "@starting-style", `[data-scroll-behavior="outside"]`} {
		if !strings.Contains(all, want) {
			t.Errorf("recipe CSS lacks %s:\n%s", want, all)
		}
	}
}
