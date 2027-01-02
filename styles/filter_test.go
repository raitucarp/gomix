package styles

import (
	"testing"

	"github.com/raitucarp/gomix/value"
)

// wantFilters is the filter every filter utility writes: each of the
// filter functions, left out when not set.
const wantFilters = "filter:var(--blur,) var(--brightness,) var(--contrast,) var(--grayscale,) var(--hue-rotate,) var(--invert,) var(--saturate,) var(--sepia,) var(--drop-shadow,)"

// wantBackdropFilters is the backdrop filter every backdrop filter utility
// writes.
const wantBackdropFilters = "backdrop-filter:var(--backdrop-blur,) var(--backdrop-brightness,) var(--backdrop-contrast,) var(--backdrop-grayscale,) var(--backdrop-hue-rotate,) var(--backdrop-invert,) var(--backdrop-opacity,) var(--backdrop-saturate,) var(--backdrop-sepia,)"

// TestFiltersMatchTailwind checks the filters that take no value and the
// hue rotations against the CSS Tailwind CSS v4 writes.
func TestFiltersMatchTailwind(t *testing.T) {
	cases := []struct {
		name string
		prop ApplyProp
		want string
	}{
		{"Grayscale()", Grayscale(), ".c{--grayscale:grayscale(100%);" + wantFilters + "}"},
		{"Grayscale(50)", Grayscale(50), ".c{--grayscale:grayscale(50%);" + wantFilters + "}"},
		{"Invert()", Invert(), ".c{--invert:invert(100%);" + wantFilters + "}"},
		{"Sepia()", Sepia(), ".c{--sepia:sepia(100%);" + wantFilters + "}"},
		{"HueRotate(90)", HueRotate(90), ".c{--hue-rotate:hue-rotate(90deg);" + wantFilters + "}"},
		{"HueRotate(-45)", HueRotate(-45), ".c{--hue-rotate:hue-rotate(calc(45deg * -1));" + wantFilters + "}"},
		{"HueRotate(0.5)", HueRotate(0.5), ".c{--hue-rotate:hue-rotate(0.5deg);" + wantFilters + "}"},
		{"HueRotate(Literal)", HueRotate(value.Literal("0.5turn")), ".c{--hue-rotate:hue-rotate(0.5turn);" + wantFilters + "}"},
		{"BackdropGrayscale()", BackdropGrayscale(), ".c{--backdrop-grayscale:grayscale(100%);" + wantBackdropFilters + "}"},
		{"BackdropInvert()", BackdropInvert(), ".c{--backdrop-invert:invert(100%);" + wantBackdropFilters + "}"},
		{"BackdropSepia()", BackdropSepia(), ".c{--backdrop-sepia:sepia(100%);" + wantBackdropFilters + "}"},
		{"BackdropHueRotate(-15)", BackdropHueRotate(-15), ".c{--backdrop-hue-rotate:hue-rotate(calc(15deg * -1));" + wantBackdropFilters + "}"},
		{"BackdropHueRotate(2.5)", BackdropHueRotate(2.5), ".c{--backdrop-hue-rotate:hue-rotate(2.5deg);" + wantBackdropFilters + "}"},
	}
	for _, c := range cases {
		if css := renderCSS(t, ".c", c.prop); css != c.want {
			t.Errorf("%s:\n got %s\nwant %s", c.name, css, c.want)
		}
	}
}

// TestFilterUtilityValues checks the declarations of every filter and
// backdrop filter utility against the CSS Tailwind CSS v4 writes for the
// same utility: each sets its own filter function and writes the filter
// from all of them.
func TestFilterUtilityValues(t *testing.T) {
	cases := []struct {
		name string
		prop ApplyProp
		want string
	}{
		{"FilterNone()", FilterNone(), ".c{filter:none}"},
		{"Filter(Literal)", Filter(value.Literal("url(#noise)")), ".c{filter:url(#noise)}"},
		{"BlurXs()", BlurXs(), ".c{--blur:blur(var(--blur-xs));" + wantFilters + "}"},
		{"BlurSm()", BlurSm(), ".c{--blur:blur(var(--blur-sm));" + wantFilters + "}"},
		{"BlurMd()", BlurMd(), ".c{--blur:blur(var(--blur-md));" + wantFilters + "}"},
		{"BlurLg()", BlurLg(), ".c{--blur:blur(var(--blur-lg));" + wantFilters + "}"},
		{"BlurXl()", BlurXl(), ".c{--blur:blur(var(--blur-xl));" + wantFilters + "}"},
		{"Blur2xl()", Blur2xl(), ".c{--blur:blur(var(--blur-2xl));" + wantFilters + "}"},
		{"Blur3xl()", Blur3xl(), ".c{--blur:blur(var(--blur-3xl));" + wantFilters + "}"},
		{"BlurNone()", BlurNone(), ".c{--blur:initial;" + wantFilters + "}"},
		{"Blur(Px)", Blur(value.Px(2)), ".c{--blur:blur(2px);" + wantFilters + "}"},
		{"Brightness(50)", Brightness(50), ".c{--brightness:brightness(50%);" + wantFilters + "}"},
		{"Brightness(Number)", Brightness(value.Number(1.75)), ".c{--brightness:brightness(1.75);" + wantFilters + "}"},
		{"Contrast(125)", Contrast(125), ".c{--contrast:contrast(125%);" + wantFilters + "}"},
		{"Invert(20)", Invert(20), ".c{--invert:invert(20%);" + wantFilters + "}"},
		{"Saturate(150)", Saturate(150), ".c{--saturate:saturate(150%);" + wantFilters + "}"},
		{"Sepia(Percent)", Sepia(value.Percent(30)), ".c{--sepia:sepia(30%);" + wantFilters + "}"},
		{"DropShadowNone()", DropShadowNone(), ".c{--drop-shadow:initial;" + wantFilters + "}"},
		{"BackdropFilterNone()", BackdropFilterNone(), ".c{backdrop-filter:none}"},
		{"BackdropFilter(Literal)", BackdropFilter(value.Literal("url(#noise)")), ".c{backdrop-filter:url(#noise)}"},
		{"BackdropBlurXs()", BackdropBlurXs(), ".c{--backdrop-blur:blur(var(--blur-xs));" + wantBackdropFilters + "}"},
		{"BackdropBlurSm()", BackdropBlurSm(), ".c{--backdrop-blur:blur(var(--blur-sm));" + wantBackdropFilters + "}"},
		{"BackdropBlurMd()", BackdropBlurMd(), ".c{--backdrop-blur:blur(var(--blur-md));" + wantBackdropFilters + "}"},
		{"BackdropBlurLg()", BackdropBlurLg(), ".c{--backdrop-blur:blur(var(--blur-lg));" + wantBackdropFilters + "}"},
		{"BackdropBlurXl()", BackdropBlurXl(), ".c{--backdrop-blur:blur(var(--blur-xl));" + wantBackdropFilters + "}"},
		{"BackdropBlur2xl()", BackdropBlur2xl(), ".c{--backdrop-blur:blur(var(--blur-2xl));" + wantBackdropFilters + "}"},
		{"BackdropBlur3xl()", BackdropBlur3xl(), ".c{--backdrop-blur:blur(var(--blur-3xl));" + wantBackdropFilters + "}"},
		{"BackdropBlurNone()", BackdropBlurNone(), ".c{--backdrop-blur:initial;" + wantBackdropFilters + "}"},
		{"BackdropBlur(Px)", BackdropBlur(value.Px(6)), ".c{--backdrop-blur:blur(6px);" + wantBackdropFilters + "}"},
		{"BackdropBrightness(150)", BackdropBrightness(150), ".c{--backdrop-brightness:brightness(150%);" + wantBackdropFilters + "}"},
		{"BackdropContrast(75)", BackdropContrast(75), ".c{--backdrop-contrast:contrast(75%);" + wantBackdropFilters + "}"},
		{"BackdropGrayscale(40)", BackdropGrayscale(40), ".c{--backdrop-grayscale:grayscale(40%);" + wantBackdropFilters + "}"},
		{"BackdropInvert(Number)", BackdropInvert(value.Number(0.5)), ".c{--backdrop-invert:invert(0.5);" + wantBackdropFilters + "}"},
		{"BackdropOpacity(60)", BackdropOpacity(60), ".c{--backdrop-opacity:opacity(60%);" + wantBackdropFilters + "}"},
		{"BackdropSaturate(200)", BackdropSaturate(200), ".c{--backdrop-saturate:saturate(200%);" + wantBackdropFilters + "}"},
		{"BackdropSepia(50)", BackdropSepia(50), ".c{--backdrop-sepia:sepia(50%);" + wantBackdropFilters + "}"},
	}
	for _, c := range cases {
		if css := renderCSS(t, ".c", c.prop); css != c.want {
			t.Errorf("%s:\n got %s\nwant %s", c.name, css, c.want)
		}
	}
}

// TestFiltersCombineInAnyOrder resolves the filter and backdrop filter of
// an element the way a browser substitutes its variables, and checks that
// the filter utilities combine whatever order they are given in, the drop
// shadow keeping its colour, and that one removed leaves the others.
func TestFiltersCombineInAnyOrder(t *testing.T) {
	shadow := DropShadow(value.Literal("0 1px 2px rgb(0 0 0 / 0.2)"))
	cases := []struct {
		name     string
		property string
		props    []ApplyProp
		want     string
	}{
		{"blur, drop shadow", "filter", []ApplyProp{Blur(value.Px(4)), shadow},
			"blur(4px) drop-shadow(0 1px 2px rgb(0 0 0 / 0.2))"},
		{"blur, drop shadow colour", "filter", []ApplyProp{Blur(value.Px(4)), shadow, DropShadowColor(value.Hex("#0ea5e9"))},
			"blur(4px) drop-shadow(0 1px 2px #0ea5e9)"},
		{"every filter", "filter", []ApplyProp{
			Blur(value.Px(2)), Brightness(110), Contrast(120), Grayscale(), HueRotate(90), Invert(10), Saturate(150), Sepia(20), shadow,
		}, "blur(2px) brightness(110%) contrast(120%) grayscale(100%) hue-rotate(90deg) invert(10%) saturate(150%) sepia(20%) drop-shadow(0 1px 2px rgb(0 0 0 / 0.2))"},
		{"blur removed", "filter", []ApplyProp{BlurNone(), Brightness(50)}, "brightness(50%)"},
		{"drop shadow removed", "filter", []ApplyProp{DropShadowNone(), Grayscale()}, "grayscale(100%)"},
		{"backdrop blur, brightness", "backdrop-filter", []ApplyProp{BackdropBlur(value.Px(8)), BackdropBrightness(150)},
			"blur(8px) brightness(150%)"},
		{"every backdrop filter", "backdrop-filter", []ApplyProp{
			BackdropBlur(value.Px(2)), BackdropBrightness(110), BackdropContrast(120), BackdropGrayscale(), BackdropHueRotate(90),
			BackdropInvert(10), BackdropOpacity(60), BackdropSaturate(150), BackdropSepia(20),
		}, "blur(2px) brightness(110%) contrast(120%) grayscale(100%) hue-rotate(90deg) invert(10%) opacity(60%) saturate(150%) sepia(20%)"},
		{"backdrop blur removed", "backdrop-filter", []ApplyProp{BackdropBlurNone(), BackdropOpacity(50)}, "opacity(50%)"},
	}
	for _, c := range cases {
		orders := everyOrder(c.props)
		if len(c.props) > 4 {
			// Every order of nine utilities is too many; reversed is enough
			// to show that the order does not matter.
			reversed := make([]ApplyProp, len(c.props))
			for index, prop := range c.props {
				reversed[len(c.props)-1-index] = prop
			}
			orders = [][]ApplyProp{c.props, reversed}
		}
		for _, order := range orders {
			got, valid := computedValue(order, c.property)
			if !valid || got != c.want {
				t.Errorf("%s: %s resolves to %q (valid %v), want %q", c.name, c.property, got, valid, c.want)
			}
		}
	}
}
