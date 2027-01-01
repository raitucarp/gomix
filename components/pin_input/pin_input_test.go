package pin_input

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

func TestCellsAreOneCharacterFieldsSharingTheName(t *testing.T) {
	markup := render(Root().Name("code").Length(6).Label("Verification code"))
	if count := strings.Count(markup, `name="code"`); count != 6 {
		t.Errorf("want 6 named cells, got %d:\n%s", count, markup)
	}
	for _, want := range []string{`role="group"`, `aria-label="Verification code"`, `maxlength="1"`, `inputmode="numeric"`, `pattern="[0-9]"`, `aria-label="Digit 1 of 6"`, `aria-label="Digit 6 of 6"`, `data-index="5"`, `x-bind="cell"`} {
		if !strings.Contains(markup, want) {
			t.Errorf("pin input lacks %s:\n%s", want, markup)
		}
	}
}

func TestOptionsKeepTheirEffectWhateverTheOrder(t *testing.T) {
	first := render(Root().Mask().Name("pin").Length(3).DefaultValue("12"))
	second := render(Root().DefaultValue("12").Length(3).Name("pin").Mask())
	if first != second {
		t.Errorf("option order changes the result:\n%s\n%s", first, second)
	}
	if strings.Count(first, `type="password"`) != 3 || !strings.Contains(first, `value="1"`) || !strings.Contains(first, `value="2"`) {
		t.Errorf("mask or default value lost:\n%s", first)
	}
}

func TestOneTimeCodeAutocompletesTheFirstCell(t *testing.T) {
	markup := render(Root().OneTimeCode())
	if strings.Count(markup, `autocomplete="one-time-code"`) != 1 || !strings.Contains(markup, `data-index="0" maxlength="1" pattern="[0-9]" autocomplete="one-time-code"`) {
		t.Errorf("one-time-code not on the first cell only:\n%s", markup)
	}
}

func TestTypeChangesPatternAndBehaviour(t *testing.T) {
	markup := render(Root().TypeAlphanumeric().AutoSubmit())
	for _, want := range []string{`pattern="[A-Za-z0-9]"`, `"type":"alphanumeric"`, `"autoSubmit":true`, `aria-label="Character 1 of 4"`} {
		if !strings.Contains(markup, want) {
			t.Errorf("alphanumeric pin input lacks %s:\n%s", want, markup)
		}
	}
	if strings.Contains(markup, "inputmode") {
		t.Errorf("alphanumeric cells ask for a numeric keyboard:\n%s", markup)
	}
}

func TestStatesReachEveryCell(t *testing.T) {
	markup := render(Root().Disabled().Invalid().Required())
	for _, want := range []string{" disabled", " required", `aria-invalid="true"`} {
		if strings.Count(markup, want) != 4 {
			t.Errorf("want %s on 4 cells:\n%s", want, markup)
		}
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := render(Root().Variant(Subtle).Size(SizeLg).Type(Alphabetic).Palette(ui.PaletteTeal))
	short := render(Root().VariantSubtle().SizeLarge().TypeAlphabetic().PaletteTeal())
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	for _, attribute := range []string{`data-variant="subtle"`, `data-size="lg"`, `data-palette="teal"`} {
		if !strings.Contains(short, attribute) {
			t.Errorf("missing %s", attribute)
		}
	}
}

func TestScriptDefinesEveryBinding(t *testing.T) {
	if err := behavior.CheckScript(scripts, pinInputData, cellBinding); err != nil {
		t.Fatal(err)
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	rules := recipe.CSS(theme.Default)
	assertValidCSS(t, rules)
	all := strings.Join(rules, "\n")
	for _, want := range []string{":where([data-attached]) .gomix-pin-input__input", "margin-inline-start:-1px", "text-align:center"} {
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
