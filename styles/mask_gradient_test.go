package styles

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/theme"
	"github.com/raitucarp/gomix/value"
)

// maskStopsOf is what the mask gradient named name reads for its stops.
func maskStopsOf(name string) string {
	return "var(--" + name + "-from-color, black) var(--" + name + "-from, 0%), var(--" + name + "-to-color, transparent) var(--" + name + "-to, 100%)"
}

// TestMaskGradientUtilityValues checks that each mask stop utility sets its
// own variable and writes the whole gradient, reading every variable with
// its default.
func TestMaskGradientUtilityValues(t *testing.T) {
	top := "mask-image:linear-gradient(to top, " + maskStopsOf("mask-top") + ")"
	cases := []struct {
		name string
		prop ApplyProp
		want []string
	}{
		{"MaskTopFrom(4)", MaskTopFrom(4), []string{"--mask-top-from:calc(var(--spacing) * 4)", top}},
		{"MaskTopFrom(Percent(50))", MaskTopFrom(value.Percent(50)), []string{"--mask-top-from:50%", top}},
		{"MaskTopFrom(Hex)", MaskTopFrom(value.Hex("#0008")), []string{"--mask-top-from-color:#0008", top}},
		{"MaskTopTo(Percent(90))", MaskTopTo(value.Percent(90)), []string{"--mask-top-to:90%", top}},
		{"MaskRightTo(2.5)", MaskRightTo(2.5), []string{"--mask-right-to:calc(var(--spacing) * 2.5)", "mask-image:linear-gradient(to right, " + maskStopsOf("mask-right") + ")"}},
		{"MaskBottomFrom(Percent(10))", MaskBottomFrom(value.Percent(10)), []string{"mask-image:linear-gradient(to bottom, " + maskStopsOf("mask-bottom") + ")"}},
		{"MaskLeftTo(Percent(80))", MaskLeftTo(value.Percent(80)), []string{"mask-image:linear-gradient(to left, " + maskStopsOf("mask-left") + ")"}},
		{"MaskYTo(Percent(90))", MaskYTo(value.Percent(90)), []string{
			"--mask-top-to:90%", "--mask-bottom-to:90%",
			"mask-image:linear-gradient(to top, " + maskStopsOf("mask-top") + "), linear-gradient(to bottom, " + maskStopsOf("mask-bottom") + ")",
			"mask-composite:intersect",
		}},
		{"MaskXFrom(Percent(20))", MaskXFrom(value.Percent(20)), []string{
			"--mask-right-from:20%", "--mask-left-from:20%",
			"mask-image:linear-gradient(to right, " + maskStopsOf("mask-right") + "), linear-gradient(to left, " + maskStopsOf("mask-left") + ")",
			"mask-composite:intersect",
		}},
		{"MaskLinear(45)", MaskLinear(45), []string{"--mask-linear-position:45deg", "mask-image:linear-gradient(var(--mask-linear-position, 0deg), " + maskStopsOf("mask-linear") + ")"}},
		{"MaskLinear(-45)", MaskLinear(-45), []string{"--mask-linear-position:calc(45deg * -1)"}},
		{"MaskLinearFrom(Percent(30))", MaskLinearFrom(value.Percent(30)), []string{"--mask-linear-from:30%", "mask-image:linear-gradient(var(--mask-linear-position, 0deg), "}},
		{"MaskRadial()", MaskRadial(), []string{"mask-image:radial-gradient(var(--mask-radial-shape, ellipse) var(--mask-radial-size, farthest-corner) at var(--mask-radial-position, center), " + maskStopsOf("mask-radial") + ")"}},
		{"MaskRadialTo(Percent(70))", MaskRadialTo(value.Percent(70)), []string{"--mask-radial-to:70%", "mask-image:radial-gradient(var(--mask-radial-shape, ellipse)"}},
		{"MaskConic(-90)", MaskConic(-90), []string{"--mask-conic-position:calc(90deg * -1)", "mask-image:conic-gradient(from var(--mask-conic-position, 0deg), " + maskStopsOf("mask-conic") + ")"}},
		{"MaskConicTo(Percent(75))", MaskConicTo(value.Percent(75)), []string{"--mask-conic-to:75%"}},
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

// TestMaskStopsCombineInAnyOrder resolves the mask image of an element
// the way a browser substitutes its variables, and checks that the from
// and to utilities of one gradient combine whatever order they are given
// in.
func TestMaskStopsCombineInAnyOrder(t *testing.T) {
	from, to := MaskTopFrom(value.Percent(50)), MaskTopTo(value.Percent(90))
	cases := []struct {
		name  string
		props []ApplyProp
		want  string
	}{
		{"from only", []ApplyProp{from}, "linear-gradient(to top, black 50%, transparent 100%)"},
		{"from, to", []ApplyProp{from, to}, "linear-gradient(to top, black 50%, transparent 90%)"},
		{"to, from", []ApplyProp{to, from}, "linear-gradient(to top, black 50%, transparent 90%)"},
		{"linear angle", []ApplyProp{MaskLinearTo(value.Percent(60)), MaskLinear(30)}, "linear-gradient(30deg, black 0%, transparent 60%)"},
		{"conic angle", []ApplyProp{MaskConic(90), MaskConicFrom(value.Percent(25))}, "conic-gradient(from 90deg, black 25%, transparent 100%)"},
		{"radial shape", []ApplyProp{MaskRadialFrom(value.Percent(40)), MaskCircle()}, "radial-gradient(circle farthest-corner at center, black 40%, transparent 100%)"},
	}
	for _, c := range cases {
		declarations := ApplyStyle(theme.Default, c.props...)[defaultVar]
		computed := map[string]string{}
		for property, propertyValue := range declarations {
			computed[string(property)] = propertyValue
		}
		got, valid := substituteVariables(computed, computed["mask-image"])
		if !valid || got != c.want {
			t.Errorf("%s: mask-image resolves to %q (valid %v), want %q", c.name, got, valid, c.want)
		}
	}
}
