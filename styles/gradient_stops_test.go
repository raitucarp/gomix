package styles

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/theme"
	"github.com/raitucarp/gomix/value"
)

// The stops From and To write, and those Via writes, with every variable
// read with its default.
const (
	wantTwoStops   = "var(--gradient-via-stops, var(--gradient-from, #0000) var(--gradient-from-position, 0%), var(--gradient-to, #0000) var(--gradient-to-position, 100%))"
	wantThreeStops = "var(--gradient-from, #0000) var(--gradient-from-position, 0%), var(--gradient-via, #0000) var(--gradient-via-position, 50%), var(--gradient-to, #0000) var(--gradient-to-position, 100%)"
)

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

		{"BgLinearToT()", BgLinearToT(), []string{"background-image:linear-gradient(to top in oklab, var(--gradient-stops))"}},
		{"BgLinearToTr()", BgLinearToTr(), []string{"background-image:linear-gradient(to top right in oklab, var(--gradient-stops))"}},
		{"BgLinearToR()", BgLinearToR(), []string{"background-image:linear-gradient(to right in oklab, var(--gradient-stops))"}},
		{"BgLinearToBr()", BgLinearToBr(), []string{"background-image:linear-gradient(to bottom right in oklab, var(--gradient-stops))"}},
		{"BgLinearToB()", BgLinearToB(), []string{"background-image:linear-gradient(to bottom in oklab, var(--gradient-stops))"}},
		{"BgLinearToBl()", BgLinearToBl(), []string{"background-image:linear-gradient(to bottom left in oklab, var(--gradient-stops))"}},
		{"BgLinearToL()", BgLinearToL(), []string{"background-image:linear-gradient(to left in oklab, var(--gradient-stops))"}},
		{"BgLinearToTl()", BgLinearToTl(), []string{"background-image:linear-gradient(to top left in oklab, var(--gradient-stops))"}},
		{"BgLinear(Number(90))", BgLinear(value.Number(90)), []string{"background-image:linear-gradient(90deg in oklab, var(--gradient-stops))"}},
		{"BgLinear(Number(-45))", BgLinear(value.Number(-45)), []string{"background-image:linear-gradient(calc(45deg * -1) in oklab, var(--gradient-stops))"}},
		{"BgLinear(Degree(30))", BgLinear(value.Degree(30)), []string{"background-image:linear-gradient(30.00deg in oklab, var(--gradient-stops))"}},
		{"BgLinear(Literal)", BgLinear(value.Literal("red, blue")), []string{"background-image:linear-gradient(var(--gradient-stops, red, blue))"}},
		{"BgRadial()", BgRadial(), []string{"background-image:radial-gradient(in oklab, var(--gradient-stops))"}},
		{"BgRadial(Literal)", BgRadial(value.Literal("circle, red, blue")), []string{"background-image:radial-gradient(var(--gradient-stops, circle, red, blue))"}},
		{"BgConic()", BgConic(), []string{"background-image:conic-gradient(in oklab, var(--gradient-stops))"}},
		{"BgConic(Number(180))", BgConic(value.Number(180)), []string{"background-image:conic-gradient(from 180deg in oklab, var(--gradient-stops))"}},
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
// the colour stops combine whatever order the utilities are given in.
func TestGradientStopsCombineInAnyOrder(t *testing.T) {
	from, via, to := From(value.Hex("#0ea5e9")), Via(value.Hex("#14b8a6")), To(value.Hex("#10b981"))
	cases := []struct {
		name  string
		props []ApplyProp
		want  string
	}{
		{"from, to", []ApplyProp{from, to}, "linear-gradient(to right in oklab, #0ea5e9 0%, #10b981 100%)"},
		{"to, from", []ApplyProp{to, from}, "linear-gradient(to right in oklab, #0ea5e9 0%, #10b981 100%)"},
		{"from only", []ApplyProp{from}, "linear-gradient(to right in oklab, #0ea5e9 0%, #0000 100%)"},
		{"from, via, to", []ApplyProp{from, via, to}, "linear-gradient(to right in oklab, #0ea5e9 0%, #14b8a6 50%, #10b981 100%)"},
		{"via, from, to", []ApplyProp{via, from, to}, "linear-gradient(to right in oklab, #0ea5e9 0%, #14b8a6 50%, #10b981 100%)"},
		{"to, from, via", []ApplyProp{to, from, via}, "linear-gradient(to right in oklab, #0ea5e9 0%, #14b8a6 50%, #10b981 100%)"},
		{"positions", []ApplyProp{From(value.Percent(10)), from, Via(value.Percent(30)), via, to, To(value.Percent(90))},
			"linear-gradient(to right in oklab, #0ea5e9 10%, #14b8a6 30%, #10b981 90%)"},
	}
	for _, c := range cases {
		props := append([]ApplyProp{BgLinearToR()}, c.props...)
		declarations := ApplyStyle(theme.Default, props...)[defaultVar]
		computed := map[string]string{}
		for property, propertyValue := range declarations {
			computed[string(property)] = propertyValue
		}
		got, valid := substituteVariables(computed, computed["background-image"])
		if !valid || got != c.want {
			t.Errorf("%s: background-image resolves to %q (valid %v), want %q", c.name, got, valid, c.want)
		}
	}
}

// substituteVariables replaces each var() in text by the value of its
// variable in declarations, or by its fallback when the variable is not
// set, as a browser does. It reports false when a variable is neither set
// nor given a fallback, which makes the declaration invalid.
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
	if !isSet {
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
