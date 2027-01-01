package floating_panel

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/i18n"
	"github.com/raitucarp/gomix/theme"

	"io/fs"
	"regexp"
	"strings"
	"testing"

	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

var expectedCSS = []string{".gomix-floating-panel__resize-trigger", `[data-axis=bottom-end]`, "[data-stage=minimized]", ":is([hidden])"}

func notes() *RootComponent {
	return Root("notes",
		Trigger(element.Text("Notes")),
		Content(
			Header(
				Title(element.Text("Notes")),
				Control(StageTrigger(StageMinimized), StageTrigger(StageMaximized), StageTrigger(StageDefault), CloseTrigger()),
			),
			Body(element.Text("Write here.")),
		),
	)
}

func TestTriggerTogglesAManualPopover(t *testing.T) {
	html := notes().Element().RenderIn(i18n.English)
	for _, want := range []string{
		`popovertarget="notes"`, `aria-controls="notes"`, `aria-haspopup="dialog"`,
		`id="notes"`, `popover="manual"`, `role="dialog"`, `aria-labelledby="notes-title"`, `id="notes-title"`,
		`popovertargetaction="hide"`, `aria-label="Close"`,
		`gomixFloatingPanel({&#34;width&#34;:320,&#34;height&#34;:256,&#34;minimumWidth&#34;:200,&#34;minimumHeight&#34;:120})`,
		`data-part="header" tabindex="0"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s in\n%s", want, html)
		}
	}
}

func TestStageTriggersAndResizeTriggers(t *testing.T) {
	html := notes().Element().RenderIn(i18n.English)
	for _, want := range []string{
		`data-stage="minimized" aria-label="Minimize"`, `data-stage="maximized" aria-label="Maximize"`,
		`data-stage="default" aria-label="Restore" hidden`, `data-glyph="maximize"`, `data-glyph="restore"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s in\n%s", want, html)
		}
	}
	if count := strings.Count(html, `data-part="resize-trigger"`); count != len(resizeAxes) {
		t.Errorf("expected %d resize triggers, found %d", len(resizeAxes), count)
	}
}

func TestOptionsReachTheBehaviour(t *testing.T) {
	html := notes().DefaultSize(400, 300).DefaultPosition(24, 48).MinimumSize(240, 160).
		DisableDrag().DisableResize().KeepOnEscape().DefaultOpen().Element().RenderIn(i18n.English)
	for _, want := range []string{
		"width&#34;:400", "height&#34;:300", "x&#34;:24", "y&#34;:48", "minimumWidth&#34;:240",
		"disableDrag&#34;:true", "disableResize&#34;:true", "keepOnEscape&#34;:true", "open&#34;:true",
		"data-disable-resize",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s in\n%s", want, html)
		}
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := notes().Size(SizeSm).Palette(ui.PaletteOrange).Element().RenderIn(i18n.English)
	short := notes().SizeSmall().PaletteOrange().Element().RenderIn(i18n.English)
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	for _, attribute := range []string{`data-size="sm"`, `data-palette="orange"`} {
		if !strings.Contains(short, attribute) {
			t.Errorf("missing %s", attribute)
		}
	}
}

func TestScriptDefinesAndRegistersTheBehaviour(t *testing.T) {
	content, err := fs.ReadFile(scripts, "scripts/"+floatingPanelData+".js")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(content), "function "+floatingPanelData+"(") || !strings.Contains(string(content), `Alpine.data("`+floatingPanelData+`", `+floatingPanelData+`)`) {
		t.Errorf("%s.js does not define and register %s", floatingPanelData, floatingPanelData)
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
