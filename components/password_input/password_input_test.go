package password_input

import (
	"html"
	"strings"
	"testing"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func TestFieldIsANativePasswordInput(t *testing.T) {
	markup := render(Root().Name("password").Placeholder("Your password").Required())
	for _, want := range []string{`type="password"`, `name="password"`, `autocomplete="current-password"`, `placeholder="Your password"`, "required", `x-bind="input"`} {
		if !strings.Contains(markup, want) {
			t.Errorf("field lacks %s:\n%s", want, markup)
		}
	}
}

func TestToggleIsAPressedButtonHiddenUntilScripted(t *testing.T) {
	markup := render(Root())
	for _, want := range []string{`type="button"`, `aria-label="Show password"`, `aria-pressed="false"`, `x-bind="toggle"`, `data-glyph="eye"`, `data-glyph="eye-off"`, "hidden"} {
		if !strings.Contains(markup, want) {
			t.Errorf("toggle lacks %s:\n%s", want, markup)
		}
	}
	visible := render(Root().DefaultVisible())
	for _, want := range []string{`type="text"`, `aria-pressed="true"`, `"visible":true`} {
		if !strings.Contains(visible, want) {
			t.Errorf("visible password lacks %s:\n%s", want, visible)
		}
	}
}

func TestStrengthAddsAMeterAndItsLabels(t *testing.T) {
	markup := render(Root().Strength())
	for _, want := range []string{"<meter", `max="4"`, `optimum="4"`, `aria-live="polite"`, `x-bind="meter"`, "Too weak", "Strong"} {
		if !strings.Contains(markup, want) {
			t.Errorf("strength meter lacks %s:\n%s", want, markup)
		}
	}
	if strings.Contains(render(Root()), "<meter") {
		t.Error("meter rendered without Strength")
	}
	if custom := render(Root().Strength("1", "2", "3", "4", "5")); !strings.Contains(custom, `"labels":["1","2","3","4","5"]`) {
		t.Errorf("custom labels not passed:\n%s", custom)
	}
}

func TestDisabledDisablesFieldAndToggle(t *testing.T) {
	markup := render(Root().Disabled())
	if strings.Count(markup, "disabled") < 3 {
		t.Errorf("field and toggle not both disabled:\n%s", markup)
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := render(Root().Variant(Subtle).Size(SizeLg).Palette(ui.PaletteBlue).AutoComplete(NewPassword))
	short := render(Root().VariantSubtle().SizeLarge().PaletteBlue().AutoCompleteNewPassword())
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	for _, attribute := range []string{`data-variant="subtle"`, `data-size="lg"`, `data-palette="blue"`, `autocomplete="new-password"`} {
		if !strings.Contains(short, attribute) {
			t.Errorf("missing %s", attribute)
		}
	}
}

func TestScriptDefinesEveryBinding(t *testing.T) {
	var messages []behavior.ScriptMessage
	for _, said := range strengthMessages {
		messages = append(messages, said.message)
	}
	if err := behavior.CheckMessages(scripts, passwordInputData, messages...); err != nil {
		t.Error(err)
	}
	err := behavior.CheckScript(scripts, passwordInputData, inputBinding, toggleBinding, showGlyphBinding, hideGlyphBinding, strengthBinding, meterBinding, strengthTextBinding)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(render(Root()), `x-data="gomixPasswordInput({})"`) {
		t.Error("root does not attach the behaviour")
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	rules := recipe.CSS(theme.Default)
	assertValidCSS(t, rules)
	all := strings.Join(rules, "\n")
	for _, want := range []string{".gomix-password-input__toggle", "[hidden]", "display:none", `[data-variant="flushed"]`} {
		if !strings.Contains(all, want) {
			t.Errorf("recipe CSS lacks %s:\n%s", want, all)
		}
	}
}

// render renders a component with its attributes unescaped, so JSON options
// read as written.
func render(component components.IsComponent) string {
	return html.UnescapeString(component.Element().Render())
}

func assertValidCSS(t *testing.T, rules []string) {
	t.Helper()
	for _, rule := range rules {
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
		if strings.Contains(rule, ":;") || strings.Contains(rule, ":}") {
			t.Errorf("empty declaration in %q", rule)
		}
	}
}
