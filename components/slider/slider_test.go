package slider

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/i18n"
	"github.com/raitucarp/gomix/theme"

	"html"
	"strings"
	"testing"

	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func TestSingleSliderIsANativeRange(t *testing.T) {
	markup := render(Root().Name("volume").Label("Volume").DefaultValue(40).ShowValue())
	for _, want := range []string{
		`<input type="range" class="gomix-slider__input"`, `name="volume"`, `min="0" max="100" step="1" value="40"`,
		`<label for="` + Root().Name("volume").inputId(0) + `" class="gomix-slider__label"`,
		`class="gomix-slider__value-text"`, `>40</output>`,
		`data-mode="single"`, `x-data="gomixSlider({"min":0,"max":100,"step":1,"orientation":"horizontal"})"`,
		`data-part="track" hidden=""`,
	} {
		if !strings.Contains(markup, want) {
			t.Errorf("slider lacks %s:\n%s", want, markup)
		}
	}
	if strings.Count(markup, `type="range"`) != 1 || strings.Count(markup, `data-part="thumb"`) != 1 {
		t.Errorf("want one input and one thumb:\n%s", markup)
	}
	if strings.Contains(markup, `aria-label=`) {
		t.Errorf("a labelled single slider needs no aria-label:\n%s", markup)
	}
}

func TestRangeSliderSubmitsBothEnds(t *testing.T) {
	markup := render(Root().Name("price").DefaultValue(80, 20).Step(5).MinimumStepsBetween(2))
	for _, want := range []string{`value="20"`, `value="80"`, `aria-label="Minimum"`, `aria-label="Maximum"`, `data-mode="range"`, `"minStepsBetween":2`, `-end"`} {
		if !strings.Contains(markup, want) {
			t.Errorf("range slider lacks %s:\n%s", want, markup)
		}
	}
	if strings.Count(markup, `name="price"`) != 2 || strings.Count(markup, `data-part="thumb"`) != 2 {
		t.Errorf("want two named inputs and two thumbs:\n%s", markup)
	}
	if strings.Index(markup, `value="20"`) > strings.Index(markup, `value="80"`) {
		t.Errorf("the lower end must come first:\n%s", markup)
	}
}

func TestMarksSitAlongTheTrack(t *testing.T) {
	markup := render(Root().Minimum(0).Maximum(200).Marks(0, 50).Mark(200, "Max"))
	for _, want := range []string{`data-value="50" data-style-default="inset-inline-start:25%"`, `>Max</span>`, `data-part="marker-group" aria-hidden="true"`} {
		if !strings.Contains(markup, want) {
			t.Errorf("marks lack %s:\n%s", want, markup)
		}
	}
	vertical := render(Root().Marks(50).OrientationVertical())
	if !strings.Contains(vertical, `data-style-default="bottom:50%"`) || !strings.Contains(vertical, `aria-orientation="vertical"`) {
		t.Errorf("vertical marks wrong:\n%s", vertical)
	}
}

func TestDisabledInputsSubmitNothing(t *testing.T) {
	markup := render(Root().DefaultValue(10, 20).Disabled())
	if strings.Count(markup, " disabled") != 2 || !strings.Contains(markup, "data-disabled") {
		t.Errorf("both inputs must be disabled:\n%s", markup)
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := render(Root().Orientation(ui.OrientationVertical).Variant(Solid).SizeLg().PalettePink())
	short := render(Root().OrientationVertical().VariantSolid().SizeLarge().PalettePink())
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	for _, attribute := range []string{`data-orientation="vertical"`, `data-variant="solid"`, `data-size="lg"`, `data-palette="pink"`} {
		if !strings.Contains(short, attribute) {
			t.Errorf("missing %s", attribute)
		}
	}
}

func TestScriptDefinesEveryBinding(t *testing.T) {
	if err := behavior.CheckScript(scripts, sliderData, controlBinding, inputBinding, trackBinding, rangeBinding, thumbBinding, valueTextBinding); err != nil {
		t.Fatal(err)
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	rules := recipe.CSS(theme.Default)
	assertValidCSS(t, rules)
	all := strings.Join(rules, "\n")
	for _, want := range []string{"accent-color:var(--gomix-palette-fill)", "writing-mode:vertical-lr", "margin-top:-10px", "border-width:2px", ".gomix-slider__track:is([hidden])"} {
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
	return html.UnescapeString(component.Element().RenderIn(i18n.English))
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

// TestEndMarksLineUpWithTheEnds checks that a mark at either end of the
// track says which, and that a horizontal slider lines its label up with
// that end, so a label wider than the thumb stays inside the slider.
func TestEndMarksLineUpWithTheEnds(t *testing.T) {
	markup := render(Root().Minimum(0).Maximum(10).Marks(0, 5, 10))
	for _, want := range []string{`data-value="0" data-edge="start"`, `data-value="10" data-edge="end"`} {
		if !strings.Contains(markup, want) {
			t.Errorf("missing %s:\n%s", want, markup)
		}
	}
	if strings.Count(markup, "data-edge") != 2 {
		t.Errorf("a mark inside the track is marked as an end:\n%s", markup)
	}
	all := strings.Join(recipe.CSS(theme.Default), "\n")
	for _, want := range []string{`[data-edge="start"]`, `[data-edge="end"]`, "align-self"} {
		if !strings.Contains(all, want) {
			t.Errorf("recipe CSS lacks %s", want)
		}
	}
}

// TestFocusRingDrawsOverTheThumbShadow checks that a focused thumb keeps
// its shadow and draws the focus ring over it: the ring is a ring, not a
// shadow that would replace the thumb's.
func TestFocusRingDrawsOverTheThumbShadow(t *testing.T) {
	halo := ui.TokenPaletteHalo.Value()
	var focused, shadowed bool
	for _, rule := range recipe.CSS(theme.Default) {
		if strings.Contains(rule, ":focus-visible") && strings.Contains(rule, "--ring-shadow:0 0 0 calc(2px") && strings.Contains(rule, "--ring-color:"+halo) {
			focused = true
		}
		if strings.Contains(rule, "--shadow:") && !strings.Contains(rule, ":focus") {
			shadowed = true
		}
		if strings.Contains(rule, "--shadow:") && strings.Contains(rule, halo) {
			t.Errorf("a shadow, not a ring, draws the focus ring: %s", rule)
		}
	}
	if !focused || !shadowed {
		t.Errorf("focused thumb rings %v, thumb has a shadow %v:\n%s", focused, shadowed, strings.Join(recipe.CSS(theme.Default), "\n"))
	}
}
