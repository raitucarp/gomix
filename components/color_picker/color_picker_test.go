package color_picker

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

func TestNativeInputIsTheFallback(t *testing.T) {
	markup := render(Root().Name("brand").DefaultValue("#EB5E4180").Label("Brand colour"))
	id := Root().Name("brand").baseId()
	for _, want := range []string{
		`<input type="color" class="gomix-color-picker__native-input"`, `id="` + id + `"`, `value="#eb5e41"`, `name="brand"`,
		`<label id="` + id + `-label" for="` + id + `"`,
		`x-data="gomixColorPicker({"value":"#EB5E4180","format":"hex","alpha":true})"`, `x-bind="nativeInput"`,
	} {
		if !strings.Contains(markup, want) {
			t.Errorf("colour picker lacks %s:\n%s", want, markup)
		}
	}
}

func TestNativeValueNormalisesHex(t *testing.T) {
	for color, want := range map[string]string{"#ABC": "#aabbcc", "abcd": "#aabbcc", "#112233": "#112233", "#11223344": "#112233", "rgb(0 0 0)": "#000000", "": "#000000"} {
		if got := nativeValue(color); got != want {
			t.Errorf("nativeValue(%q) = %q, want %q", color, got, want)
		}
	}
}

func TestPopoverFormOpensFromATrigger(t *testing.T) {
	markup := render(Root().Name("brand").Label("Brand colour"))
	id := Root().Name("brand").baseId()
	for _, want := range []string{
		`popovertarget="` + id + `-content"`, `id="` + id + `-content"`, `popover="auto"`, `id="` + id + `-trigger"`,
		`aria-labelledby="` + id + `-label ` + id + `-value"`, `x-bind="trigger"`, `x-bind="valueText"`, `data-placement="bottom-start"`,
	} {
		if !strings.Contains(markup, want) {
			t.Errorf("popover form lacks %s:\n%s", want, markup)
		}
	}
	if !strings.Contains(markup, `-value" hidden="" x-bind="trigger"`) {
		t.Errorf("trigger must wait for the script:\n%s", markup)
	}
}

func TestInlineFormHasNoTrigger(t *testing.T) {
	markup := render(Root().Inline())
	if strings.Contains(markup, "popover") || strings.Contains(markup, `data-part="trigger"`) || !strings.Contains(markup, `-content" hidden=""`) {
		t.Errorf("inline form wrong:\n%s", markup)
	}
}

func TestPickerHasEveryControl(t *testing.T) {
	markup := render(Root().Inline().Swatches("#ef4444", "rgb(34 197 94)"))
	for _, want := range []string{
		`aria-label="Saturation and brightness"`, `aria-label="Hue"`, `aria-valuemax="360"`, `aria-label="Alpha"`,
		`data-channel="hex"`, `data-channel="red"`, `data-channel="lightness"`, `data-format="hsl"`,
		`<option value="hex" selected="">HEX</option>`, `aria-label="Pick a colour from the screen"`, `data-glyph="pipette"`,
		`data-value="#ef4444"`, `data-value="rgb(34 197 94)"`, `role="group" aria-label="Swatches"`,
	} {
		if !strings.Contains(markup, want) {
			t.Errorf("picker lacks %s:\n%s", want, markup)
		}
	}
	if strings.Count(markup, `role="slider"`) != 3 {
		t.Errorf("want the area and two slider thumbs:\n%s", markup)
	}
}

func TestWithoutAlphaDropsTheAlphaSlider(t *testing.T) {
	markup := render(Root().Inline().WithoutAlpha())
	if strings.Contains(markup, `aria-label="Alpha" aria-valuemin`) || !strings.Contains(markup, `"alpha":false`) {
		t.Errorf("alpha slider still present:\n%s", markup)
	}
}

func TestDisabledLeavesTheColourOut(t *testing.T) {
	markup := render(Root().Name("brand").Disabled())
	if strings.Count(markup, " disabled") != 2 || !strings.Contains(markup, "data-disabled") {
		t.Errorf("native input and trigger must be disabled:\n%s", markup)
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := render(Root().Format(FormatHsl).Size(SizeLg).Palette(ui.PaletteCyan))
	short := render(Root().FormatHsl().SizeLarge().PaletteCyan())
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	for _, want := range []string{`"format":"hsl"`, `<option value="hsl" selected="">`, `data-size="lg"`, `data-palette="cyan"`} {
		if !strings.Contains(short, want) {
			t.Errorf("missing %s", want)
		}
	}
}

func TestScriptDefinesEveryBinding(t *testing.T) {
	err := behavior.CheckScript(scripts, colorPickerData,
		nativeInputBinding, triggerBinding, triggerSwatchBinding, valueTextBinding, contentBinding,
		areaBinding, areaThumbBinding, channelSliderBinding, channelTrackBinding, channelThumbBinding,
		channelGroupBinding, channelFieldBinding, channelInputBinding, formatSelectBinding,
		eyeDropperTriggerBinding, swatchTriggerBinding,
	)
	if err != nil {
		t.Fatal(err)
	}
	if err := behavior.CheckMessages(scripts, colorPickerData, areaValueMessage); err != nil {
		t.Error(err)
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	rules := recipe.CSS(theme.Default)
	assertValidCSS(t, rules)
	all := strings.Join(rules, "\n")
	for _, want := range []string{"[popover]:not(:popover-open)", "conic-gradient(", "touch-action:none", "border-radius:50%", ".gomix-color-picker__channel-slider:is([data-channel=alpha])"} {
		if !strings.Contains(all, want) {
			t.Errorf("recipe CSS lacks %s:\n%s", want, all)
		}
	}
	for _, invalid := range []string{"overflow:overflow", "pxpx", "infinity"} {
		if strings.Contains(all, invalid) {
			t.Errorf("recipe CSS holds %s", invalid)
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

func TestPlacementShortcutsMoveThePopover(t *testing.T) {
	long := render(Root().Placement(ui.PlacementTopEnd))
	short := render(Root().PlacementTopEnd())
	if long != short || !strings.Contains(short, `data-placement="top-end"`) {
		t.Errorf("placement shortcut differs or is missing:\n%s\n%s", long, short)
	}
}
