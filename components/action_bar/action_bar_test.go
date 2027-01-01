package action_bar

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"

	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

var expectedCSS = []string{".gomix-action-bar__content", `[data-placement="bottom-end"]`, "@starting-style"}

func fileActions() *RootComponent {
	return Root("file-actions",
		Selection(SelectionCount(), element.Text(" selected")),
		Separator(),
		CloseTrigger(),
	).Selection("files")
}

func TestBarIsAManualToolbarPopover(t *testing.T) {
	html := fileActions().Element().Render()
	for _, want := range []string{
		`id="file-actions"`, `popover="manual"`, `role="toolbar"`, `aria-label="Actions"`,
		`gomixActionBar({&#34;selection&#34;:&#34;files&#34;})`,
		`<output`, `aria-live="polite"`, `data-part="selection-count"`, `role="separator"`,
		`aria-label="Clear selection"`, `data-glyph="close"`, `data-placement="bottom"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s in\n%s", want, html)
		}
	}
}

func TestDefaultOpen(t *testing.T) {
	html := Root("bar").DefaultOpen().Element().Render()
	if !strings.Contains(html, `gomixActionBar({&#34;open&#34;:true})`) {
		t.Errorf("not open on load:\n%s", html)
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := fileActions().Placement(PlacementBottomEnd).Palette(ui.PaletteRed).Element().Render()
	short := fileActions().PlacementBottomEnd().PaletteRed().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	for _, attribute := range []string{`data-placement="bottom-end"`, `data-palette="red"`} {
		if !strings.Contains(short, attribute) {
			t.Errorf("missing %s", attribute)
		}
	}
}

func TestScriptDefinesAndRegistersTheBehaviour(t *testing.T) {
	content, err := fs.ReadFile(scripts, "scripts/"+actionBarData+".js")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(content), "function "+actionBarData+"(") || !strings.Contains(string(content), `Alpine.data("`+actionBarData+`", `+actionBarData+`)`) {
		t.Errorf("%s.js does not define and register %s", actionBarData, actionBarData)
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
