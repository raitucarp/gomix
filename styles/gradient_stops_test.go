package styles

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/value"
)

// The stops From and To write, and those Via writes, starting with the
// gradient position, with every variable read with its default.
const (
	wantTwoStops   = "var(--gradient-via-stops, var(--gradient-position, in oklab), var(--gradient-from, #0000) var(--gradient-from-position, 0%), var(--gradient-to, #0000) var(--gradient-to-position, 100%))"
	wantThreeStops = "var(--gradient-position, in oklab), var(--gradient-from, #0000) var(--gradient-from-position, 0%), var(--gradient-via, #0000) var(--gradient-via-position, 50%), var(--gradient-to, #0000) var(--gradient-to-position, 100%)"
)

// gradientOf is what a gradient utility writes: the position, and the
// image of the stops.
func gradientOf(function string, position string) []string {
	return []string{"--gradient-position:" + position, "background-image:" + function + "(var(--gradient-stops))"}
}

// TestGradientUtilityValues checks the declarations of the gradient
// utilities against the CSS Tailwind CSS v4 writes for the same utility.
func TestGradientUtilityValues(t *testing.T) {
	cases := []struct {
		name string
		prop ApplyProp
		want []string
	}{
		{"From(Hex)", From(value.Hex("#0ea5e9")), []string{"--gradient-from:#0ea5e9", "--gradient-stops:" + wantTwoStops}},
		{"From(Literal)", From(value.Literal("red")), []string{"--gradient-from:red", "--gradient-stops:" + wantTwoStops}},
		{"From(Property)", From(value.Property("brand")), []string{"--gradient-from:var(--brand)"}},
		{"From(Percent(10))", From(value.Percent(10)), []string{"--gradient-from-position:10%"}},
		{"Via(Hex)", Via(value.Hex("#14b8a6")), []string{
			"--gradient-via:#14b8a6",
			"--gradient-via-stops:" + wantThreeStops,
			"--gradient-stops:var(--gradient-via-stops)",
		}},
		{"Via(Percent(30))", Via(value.Percent(30)), []string{"--gradient-via-position:30%"}},
		{"To(Hex)", To(value.Hex("#10b981")), []string{"--gradient-to:#10b981", "--gradient-stops:" + wantTwoStops}},
		{"To(Percent(90))", To(value.Percent(90)), []string{"--gradient-to-position:90%"}},
		{"FromSky(500)", FromSky(500), []string{"--gradient-from:var(--color-sky-500)", "--gradient-stops:" + wantTwoStops}},
		{"FromBlack()", FromBlack(), []string{"--gradient-from:var(--color-black)"}},
		{"FromCurrent()", FromCurrent(), []string{"--gradient-from:currentColor"}},
		{"ViaTealDarkAlpha(300)", ViaTealDarkAlpha(300), []string{
			"--gradient-via:var(--color-teal-dark-alpha-300)",
			"--gradient-via-stops:" + wantThreeStops,
			"--gradient-stops:var(--gradient-via-stops)",
		}},
		{"ToWhiteAlpha(200)", ToWhiteAlpha(200), []string{"--gradient-to:var(--color-white-alpha-200)", "--gradient-stops:" + wantTwoStops}},
		{"ToTransparent()", ToTransparent(), []string{"--gradient-to:transparent"}},

		{"BgLinearToT()", BgLinearToT(), gradientOf("linear-gradient", "to top in oklab")},
		{"BgLinearToTr()", BgLinearToTr(), gradientOf("linear-gradient", "to top right in oklab")},
		{"BgLinearToR()", BgLinearToR(), gradientOf("linear-gradient", "to right in oklab")},
		{"BgLinearToBr()", BgLinearToBr(), gradientOf("linear-gradient", "to bottom right in oklab")},
		{"BgLinearToB()", BgLinearToB(), gradientOf("linear-gradient", "to bottom in oklab")},
		{"BgLinearToBl()", BgLinearToBl(), gradientOf("linear-gradient", "to bottom left in oklab")},
		{"BgLinearToL()", BgLinearToL(), gradientOf("linear-gradient", "to left in oklab")},
		{"BgLinearToTl()", BgLinearToTl(), gradientOf("linear-gradient", "to top left in oklab")},
		{"BgLinear(Number(90))", BgLinear(value.Number(90)), gradientOf("linear-gradient", "90deg in oklab")},
		{"BgLinear(Number(-45))", BgLinear(value.Number(-45)), gradientOf("linear-gradient", "calc(45deg * -1) in oklab")},
		{"BgLinear(Degree(30))", BgLinear(value.Degree(30)), gradientOf("linear-gradient", "30.00deg in oklab")},
		{"BgLinear(Literal)", BgLinear(value.Literal("red, blue")), []string{"--gradient-position:in oklab", "background-image:linear-gradient(var(--gradient-stops, red, blue))"}},
		{"BgLinear(Literal direction)", BgLinear(value.Literal("to right in hsl")), []string{"--gradient-position:to right in hsl", "background-image:linear-gradient(var(--gradient-stops, to right in hsl))"}},
		{"BgRadial()", BgRadial(), gradientOf("radial-gradient", "in oklab")},
		{"BgRadial(Literal)", BgRadial(value.Literal("circle, red, blue")), []string{"--gradient-position:in oklab", "background-image:radial-gradient(var(--gradient-stops, circle, red, blue))"}},
		{"BgRadial(Literal shape)", BgRadial(value.Literal("circle at center")), []string{"--gradient-position:circle at center", "background-image:radial-gradient(var(--gradient-stops, circle at center))"}},
		{"BgConic()", BgConic(), gradientOf("conic-gradient", "in oklab")},
		{"BgConic(Number(180))", BgConic(value.Number(180)), gradientOf("conic-gradient", "from 180deg in oklab")},
		{"BgConic(Literal)", BgConic(value.Literal("conic-gradient(red, blue)")), []string{"background-image:conic-gradient(red, blue)"}},
	}
	for _, c := range cases {
		css := renderCSS(t, ".c", c.prop)
		for _, want := range c.want {
			if !strings.Contains(css, want) {
				t.Errorf("%s: want %q in:\n%s", c.name, want, css)
			}
		}
	}
}

// TestGradientStopsCombineInAnyOrder resolves the background image of an
// element the way a browser substitutes its variables, and checks that
// the gradient and its colour stops combine whatever order the utilities
// are given in, the gradient keeping its direction, shape and position.
func TestGradientStopsCombineInAnyOrder(t *testing.T) {
	from, via, to := From(value.Hex("#0ea5e9")), Via(value.Hex("#14b8a6")), To(value.Hex("#10b981"))
	cases := []struct {
		name  string
		props []ApplyProp
		want  string
	}{
		{"from, to", []ApplyProp{BgLinearToR(), from, to}, "linear-gradient(to right in oklab, #0ea5e9 0%, #10b981 100%)"},
		{"from only", []ApplyProp{BgLinearToR(), from}, "linear-gradient(to right in oklab, #0ea5e9 0%, #0000 100%)"},
		{"from, via, to", []ApplyProp{BgLinearToR(), from, via, to}, "linear-gradient(to right in oklab, #0ea5e9 0%, #14b8a6 50%, #10b981 100%)"},
		{"positions", []ApplyProp{BgLinearToR(), From(value.Percent(10)), from, Via(value.Percent(30)), via, to, To(value.Percent(90))},
			"linear-gradient(to right in oklab, #0ea5e9 10%, #14b8a6 30%, #10b981 90%)"},
		{"angle", []ApplyProp{BgLinear(value.Number(45)), from, to}, "linear-gradient(45deg in oklab, #0ea5e9 0%, #10b981 100%)"},
		{"direction", []ApplyProp{BgLinear(value.Literal("to bottom in hsl")), from, to}, "linear-gradient(to bottom in hsl, #0ea5e9 0%, #10b981 100%)"},
		{"radial", []ApplyProp{BgRadial(), from, to}, "radial-gradient(in oklab, #0ea5e9 0%, #10b981 100%)"},
		{"radial shape", []ApplyProp{BgRadial(value.Literal("circle at center")), from, to}, "radial-gradient(circle at center, #0ea5e9 0%, #10b981 100%)"},
		{"radial shape, via", []ApplyProp{BgRadial(value.Literal("circle at top left")), from, via, to}, "radial-gradient(circle at top left, #0ea5e9 0%, #14b8a6 50%, #10b981 100%)"},
		{"conic", []ApplyProp{BgConic(value.Number(90)), from, via}, "conic-gradient(from 90deg in oklab, #0ea5e9 0%, #14b8a6 50%, #0000 100%)"},
		{"whole gradient, no stop", []ApplyProp{BgLinear(value.Literal("red, blue"))}, "linear-gradient(red, blue)"},
		{"whole gradient, stops", []ApplyProp{BgLinear(value.Literal("red, blue")), from, to}, "linear-gradient(in oklab, #0ea5e9 0%, #10b981 100%)"},
	}
	for _, c := range cases {
		for _, order := range everyOrder(c.props) {
			got, valid := computedValue(order, "background-image")
			if !valid || got != c.want {
				t.Errorf("%s: background-image resolves to %q (valid %v), want %q", c.name, got, valid, c.want)
			}
		}
	}
}

// substituteVariables replaces each var() in text by the value of its
// variable in declarations, or by its fallback when the variable is not
// set, as a browser does. A variable set to initial counts as not set, as
// the properties registered without an initial value are. It reports false
// when a variable is neither set nor given a fallback, which makes the
// declaration invalid.
func substituteVariables(declarations map[string]string, text string) (string, bool) {
	start := strings.Index(text, "var(")
	if start < 0 {
		return text, true
	}
	depth, end := 0, -1
	for i := start + len("var"); i < len(text); i++ {
		switch text[i] {
		case '(':
			depth++
		case ')':
			depth--
		}
		if depth == 0 {
			end = i
			break
		}
	}
	name, fallback, hasFallback := strings.Cut(text[start+len("var("):end], ",")
	replacement, isSet := declarations[strings.TrimSpace(name)]
	if !isSet || replacement == "initial" {
		if !hasFallback {
			return "", false
		}
		replacement = strings.TrimSpace(fallback)
	}
	replacement, valid := substituteVariables(declarations, replacement)
	if !valid {
		return "", false
	}
	return substituteVariables(declarations, text[:start]+replacement+text[end+1:])
}
