package splitter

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

func editor() *RootComponent {
	return Root(
		Panel("files", element.Text("Files")).DefaultSize(30).MinSize(20).MaxSize(50),
		ResizeTrigger().Label("Resize files"),
		Panel("code", element.Text("Code")),
		ResizeTrigger(),
		Panel("preview", element.Text("Preview")).MinSize(10),
	)
}

func TestPanelsShareWhatTheSizedPanelsLeave(t *testing.T) {
	html := editor().Element().Render()
	for _, want := range []string{`data-size="30"`, `data-size="35"`, `data-min-size="20"`, `data-max-size="50"`} {
		if !strings.Contains(html, want) {
			t.Errorf("splitter lacks %s:\n%s", want, html)
		}
	}
	if strings.Count(html, `data-size="35"`) != 2 {
		t.Errorf("unsized panels should split the rest:\n%s", html)
	}
}

func TestPanelsAreLaidOutByCSS(t *testing.T) {
	splitter := editor()
	files := splitter.panels[0].Element().GetData("style-default")
	if files != "flex-grow:30" {
		t.Errorf("panel style: %q", files)
	}
}

func TestResizeTriggersAreSeparatorsWithAValue(t *testing.T) {
	html := editor().Element().Render()
	for _, want := range []string{
		`role="separator"`, `tabindex="0"`, `aria-label="Resize files"`, `aria-orientation="vertical"`,
		`aria-valuenow="30"`, `aria-valuemin="20"`, `aria-valuemax="50"`,
		`aria-valuenow="35"`, `aria-valuemin="0"`, `aria-valuemax="60"`,
		`x-bind="resizeTrigger"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("splitter lacks %s:\n%s", want, html)
		}
	}
	controls := regexp.MustCompile(`aria-controls="(gomix-splitter-[a-z0-9]+-files)"`).FindStringSubmatch(html)
	if controls == nil || !strings.Contains(html, `id="`+controls[1]+`"`) {
		t.Errorf("the first trigger does not control the files panel:\n%s", html)
	}
	if editor().Element().Render() != html {
		t.Error("ids change between renders")
	}
}

func TestOrientationReachesTheBehaviourAndTheTriggers(t *testing.T) {
	html := editor().OrientationVertical().KeyboardStep(10).Element().Render()
	for _, want := range []string{
		`data-orientation="vertical"`, `aria-orientation="horizontal"`,
		`x-data="gomixSplitter({&#34;orientation&#34;:&#34;vertical&#34;,&#34;step&#34;:10})"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("vertical splitter lacks %s:\n%s", want, html)
		}
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := editor().Orientation(ui.OrientationVertical).Element().Render()
	short := editor().OrientationVertical().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
}

func TestDisabledTriggerCannotBeFocusedOrDragged(t *testing.T) {
	html := Root(Panel("a"), ResizeTrigger().Disabled(), Panel("b")).Element().Render()
	for _, want := range []string{"data-disabled", `aria-disabled="true"`} {
		if !strings.Contains(html, want) {
			t.Errorf("disabled trigger lacks %s:\n%s", want, html)
		}
	}
	if strings.Contains(html, "tabindex") {
		t.Errorf("disabled trigger is still focusable:\n%s", html)
	}
}

// TestScriptDefinesTheBehaviourAndItsBinding checks that the typed names
// match the script, which defines and registers them.
func TestScriptDefinesTheBehaviourAndItsBinding(t *testing.T) {
	content, err := fs.ReadFile(scripts, "scripts/"+string(splitterData)+".js")
	if err != nil {
		t.Fatal(err)
	}
	script := string(content)
	if !regexp.MustCompile(`\bfunction ` + string(splitterData) + `\(`).MatchString(script) {
		t.Errorf("script does not define %s", splitterData)
	}
	if !strings.Contains(script, `Alpine.data("`+string(splitterData)+`", `+string(splitterData)+`)`) {
		t.Errorf("script does not register %s", splitterData)
	}
	if !regexp.MustCompile(`(?m)^\s+` + string(resizeTriggerBinding) + `: \{`).MatchString(script) {
		t.Errorf("script does not define the %s binding", resizeTriggerBinding)
	}
	bundle, err := behavior.Script()
	if err != nil || !strings.Contains(bundle, string(splitterData)) {
		t.Errorf("the behaviour bundle lacks the splitter: %v", err)
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	all := strings.Join(recipe.CSS(theme.Default), "\n")
	for _, rule := range recipe.CSS(theme.Default) {
		assertValidCSS(t, rule)
	}
	for _, want := range []string{"cursor:col-resize", "cursor:row-resize", "flex-basis:calc(var(--spacing) * 0)", "[data-dragging]"} {
		if !strings.Contains(all, want) {
			t.Errorf("recipe CSS lacks %s:\n%s", want, all)
		}
	}
}

func assertValidCSS(t *testing.T, rule string) {
	t.Helper()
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
			return
		}
	}
}
