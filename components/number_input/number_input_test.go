package number_input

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

func TestServerRendersANativeNumberInput(t *testing.T) {
	markup := render(Root().Name("quantity").DefaultValue(2).Minimum(1).Maximum(10).Step(0.5))
	for _, want := range []string{`type="number"`, `name="quantity"`, `value="2"`, `min="1"`, `max="10"`, `step="0.5"`, `x-bind="input"`} {
		if !strings.Contains(markup, want) {
			t.Errorf("field lacks %s:\n%s", want, markup)
		}
	}
	if !strings.Contains(markup, `"min":1,"max":10,"step":0.5`) {
		t.Errorf("range not passed to the behaviour:\n%s", markup)
	}
}

func TestStepButtonsAreLabelledAndOutOfTheTabOrder(t *testing.T) {
	markup := render(Root())
	for _, want := range []string{`aria-label="Increase"`, `aria-label="Decrease"`, `tabindex="-1"`, `x-bind="increment"`, `x-bind="decrement"`, `data-glyph="chevron-up"`, "hidden"} {
		if !strings.Contains(markup, want) {
			t.Errorf("step buttons lack %s:\n%s", want, markup)
		}
	}
}

func TestStepperLayoutPutsTheFieldBetweenPlusAndMinus(t *testing.T) {
	markup := render(Root().LayoutStepper())
	decrement, input, increment := strings.Index(markup, "Decrease"), strings.Index(markup, `type="number"`), strings.Index(markup, "Increase")
	if !(decrement < input && input < increment) {
		t.Errorf("stepper order wrong:\n%s", markup)
	}
	if !strings.Contains(markup, `data-glyph="plus"`) || !strings.Contains(markup, `data-glyph="minus"`) || !strings.Contains(markup, `data-layout="stepper"`) {
		t.Errorf("stepper lacks plus and minus glyphs:\n%s", markup)
	}
}

func TestFormattingOptionsReachTheBehaviour(t *testing.T) {
	markup := render(Root().Currency("EUR").FractionDigits(2, 2).Locale("de-DE"))
	for _, want := range []string{`"style":"currency"`, `"currency":"EUR"`, `"minimumFractionDigits":2`, `"locale":"de-DE"`} {
		if !strings.Contains(markup, want) {
			t.Errorf("format lacks %s:\n%s", want, markup)
		}
	}
	if percent := render(Root().Percent()); !strings.Contains(percent, `"style":"percent"`) {
		t.Errorf("percent not set:\n%s", percent)
	}
}

func TestDisabledDisablesFieldAndButtonsInEveryLayout(t *testing.T) {
	for _, markup := range []string{render(Root().Disabled()), render(Root().Disabled().LayoutStepper())} {
		if strings.Count(markup, " disabled") < 3 {
			t.Errorf("field and buttons not all disabled:\n%s", markup)
		}
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := render(Root().Variant(Flushed).Size(SizeSm).Layout(Stepper).Palette(ui.PaletteGreen))
	short := render(Root().VariantFlushed().SizeSmall().LayoutStepper().PaletteGreen())
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	for _, attribute := range []string{`data-variant="flushed"`, `data-size="sm"`, `data-palette="green"`} {
		if !strings.Contains(short, attribute) {
			t.Errorf("missing %s", attribute)
		}
	}
}

func TestScriptDefinesEveryBinding(t *testing.T) {
	if err := behavior.CheckScript(scripts, numberInputData, inputBinding, incrementBinding, decrementBinding); err != nil {
		t.Fatal(err)
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	rules := recipe.CSS(theme.Default)
	assertValidCSS(t, rules)
	all := strings.Join(rules, "\n")
	for _, want := range []string{".gomix-number-input__increment-trigger", `[data-layout="stepper"][data-size="md"]`, "font-variant-numeric:tabular-nums"} {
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
