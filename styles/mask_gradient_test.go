package styles

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/value"
)

// maskStopsOf is what the mask gradient named name reads for its stops.
func maskStopsOf(name string) string {
	return "var(--" + name + "-from-color, black) var(--" + name + "-from, 0%), var(--" + name + "-to-color, transparent) var(--" + name + "-to, 100%)"
}

// The gradient images of the mask, as their layers hold them.
var (
	wantMaskTop    = "linear-gradient(to top, " + maskStopsOf("mask-top") + ")"
	wantMaskRight  = "linear-gradient(to right, " + maskStopsOf("mask-right") + ")"
	wantMaskBottom = "linear-gradient(to bottom, " + maskStopsOf("mask-bottom") + ")"
	wantMaskLeft   = "linear-gradient(to left, " + maskStopsOf("mask-left") + ")"
	wantMaskLinear = "linear-gradient(var(--mask-linear-position, 0deg), " + maskStopsOf("mask-linear") + ")"
	wantMaskRadial = "radial-gradient(var(--mask-radial-shape, ellipse) var(--mask-radial-size, farthest-corner) at var(--mask-radial-position, center), " + maskStopsOf("mask-radial") + ")"
	wantMaskConic  = "conic-gradient(from var(--mask-conic-position, 0deg), " + maskStopsOf("mask-conic") + ")"
)

// wantMaskImage is the mask image every mask gradient utility writes: all
// the layers, intersected, each opaque when not set.
const wantMaskImage = "mask-composite:intersect;mask-image:var(--mask-linear, linear-gradient(#fff, #fff)), var(--mask-top, linear-gradient(#fff, #fff)), var(--mask-right, linear-gradient(#fff, #fff)), var(--mask-bottom, linear-gradient(#fff, #fff)), var(--mask-left, linear-gradient(#fff, #fff)), var(--mask-radial, linear-gradient(#fff, #fff)), var(--mask-conic, linear-gradient(#fff, #fff))"

// TestMaskGradientUtilityValues checks that each mask stop utility sets its
// own variable and the layer of its gradient, and draws every layer,
// reading every variable with its default.
func TestMaskGradientUtilityValues(t *testing.T) {
	cases := []struct {
		name string
		prop ApplyProp
		want string
	}{
		{"MaskTopFrom(4)", MaskTopFrom(4), ".c{--mask-top:" + wantMaskTop + ";--mask-top-from:calc(var(--spacing) * 4);" + wantMaskImage + "}"},
		{"MaskTopFrom(Percent(50))", MaskTopFrom(value.Percent(50)), ".c{--mask-top:" + wantMaskTop + ";--mask-top-from:50%;" + wantMaskImage + "}"},
		{"MaskTopFrom(Hex)", MaskTopFrom(value.Hex("#0008")), ".c{--mask-top:" + wantMaskTop + ";--mask-top-from-color:#0008;" + wantMaskImage + "}"},
		{"MaskTopTo(Percent(90))", MaskTopTo(value.Percent(90)), ".c{--mask-top:" + wantMaskTop + ";--mask-top-to:90%;" + wantMaskImage + "}"},
		{"MaskRightTo(2.5)", MaskRightTo(2.5), ".c{--mask-right:" + wantMaskRight + ";--mask-right-to:calc(var(--spacing) * 2.5);" + wantMaskImage + "}"},
		{"MaskBottomFrom(Percent(10))", MaskBottomFrom(value.Percent(10)), ".c{--mask-bottom:" + wantMaskBottom + ";--mask-bottom-from:10%;" + wantMaskImage + "}"},
		{"MaskLeftTo(Percent(80))", MaskLeftTo(value.Percent(80)), ".c{--mask-left:" + wantMaskLeft + ";--mask-left-to:80%;" + wantMaskImage + "}"},
		{"MaskYTo(Percent(90))", MaskYTo(value.Percent(90)),
			".c{--mask-bottom:" + wantMaskBottom + ";--mask-bottom-to:90%;--mask-top:" + wantMaskTop + ";--mask-top-to:90%;" + wantMaskImage + "}"},
		{"MaskXFrom(Percent(20))", MaskXFrom(value.Percent(20)),
			".c{--mask-left:" + wantMaskLeft + ";--mask-left-from:20%;--mask-right:" + wantMaskRight + ";--mask-right-from:20%;" + wantMaskImage + "}"},
		{"MaskLinear(45)", MaskLinear(45), ".c{--mask-linear:" + wantMaskLinear + ";--mask-linear-position:45deg;" + wantMaskImage + "}"},
		{"MaskLinear(-45)", MaskLinear(-45), ".c{--mask-linear:" + wantMaskLinear + ";--mask-linear-position:calc(45deg * -1);" + wantMaskImage + "}"},
		{"MaskLinearFrom(Percent(30))", MaskLinearFrom(value.Percent(30)), ".c{--mask-linear:" + wantMaskLinear + ";--mask-linear-from:30%;" + wantMaskImage + "}"},
		{"MaskRadial()", MaskRadial(), ".c{--mask-radial:" + wantMaskRadial + ";" + wantMaskImage + "}"},
		{"MaskRadialTo(Percent(70))", MaskRadialTo(value.Percent(70)), ".c{--mask-radial:" + wantMaskRadial + ";--mask-radial-to:70%;" + wantMaskImage + "}"},
		{"MaskConic(-90)", MaskConic(-90), ".c{--mask-conic:" + wantMaskConic + ";--mask-conic-position:calc(90deg * -1);" + wantMaskImage + "}"},
		{"MaskConicTo(Percent(75))", MaskConicTo(value.Percent(75)), ".c{--mask-conic:" + wantMaskConic + ";--mask-conic-to:75%;" + wantMaskImage + "}"},
		{"MaskRadial(Literal)", MaskRadial(value.Literal("radial-gradient(black, transparent)")), ".c{mask-image:radial-gradient(black, transparent)}"},
		{"MaskCircle()", MaskCircle(), ".c{--mask-radial-shape:circle}"},
	}
	for _, c := range cases {
		if css := renderCSS(t, ".c", c.prop); css != c.want {
			t.Errorf("%s:\n got %s\nwant %s", c.name, css, c.want)
		}
	}
}

// resolvedMaskLayers writes the resolved mask image with the layers given, by
// gradient, and the others opaque.
func resolvedMaskLayers(layers map[maskGradient]string) string {
	list := make([]string, len(maskGradients))
	for index, gradient := range maskGradients {
		list[index] = "linear-gradient(#fff, #fff)"
		if layer, set := layers[gradient]; set {
			list[index] = layer
		}
	}
	return strings.Join(list, ", ")
}

// TestMaskStopsCombineInAnyOrder resolves the mask image of an element
// the way a browser substitutes its variables, and checks that the mask
// utilities combine whatever order they are given in: the from and to of
// one gradient, several sides, and a linear, a radial and a conic
// gradient.
func TestMaskStopsCombineInAnyOrder(t *testing.T) {
	from, to := MaskTopFrom(value.Percent(50)), MaskTopTo(value.Percent(90))
	cases := []struct {
		name  string
		props []ApplyProp
		want  map[maskGradient]string
	}{
		{"from only", []ApplyProp{from}, map[maskGradient]string{maskTopGradient: "linear-gradient(to top, black 50%, transparent 100%)"}},
		{"from, to", []ApplyProp{from, to}, map[maskGradient]string{maskTopGradient: "linear-gradient(to top, black 50%, transparent 90%)"}},
		{"linear angle", []ApplyProp{MaskLinearTo(value.Percent(60)), MaskLinear(30)}, map[maskGradient]string{maskLinearGradient: "linear-gradient(30deg, black 0%, transparent 60%)"}},
		{"conic angle", []ApplyProp{MaskConic(90), MaskConicFrom(value.Percent(25))}, map[maskGradient]string{maskConicGradient: "conic-gradient(from 90deg, black 25%, transparent 100%)"}},
		{"radial shape", []ApplyProp{MaskRadialFrom(value.Percent(40)), MaskCircle()}, map[maskGradient]string{maskRadialGradient: "radial-gradient(circle farthest-corner at center, black 40%, transparent 100%)"}},
		{"two sides", []ApplyProp{MaskTopFrom(value.Percent(50)), MaskLeftFrom(value.Percent(30))}, map[maskGradient]string{
			maskTopGradient:  "linear-gradient(to top, black 50%, transparent 100%)",
			maskLeftGradient: "linear-gradient(to left, black 30%, transparent 100%)",
		}},
		{"both axes and a side", []ApplyProp{MaskYFrom(value.Percent(20)), MaskXTo(value.Percent(80)), MaskLeftFrom(value.Percent(10))}, map[maskGradient]string{
			maskTopGradient:    "linear-gradient(to top, black 20%, transparent 100%)",
			maskBottomGradient: "linear-gradient(to bottom, black 20%, transparent 100%)",
			maskRightGradient:  "linear-gradient(to right, black 0%, transparent 80%)",
			maskLeftGradient:   "linear-gradient(to left, black 10%, transparent 80%)",
		}},
		{"linear, radial and conic", []ApplyProp{MaskLinear(45), MaskRadialTo(value.Percent(70)), MaskConicFrom(value.Percent(25))}, map[maskGradient]string{
			maskLinearGradient: "linear-gradient(45deg, black 0%, transparent 100%)",
			maskRadialGradient: "radial-gradient(ellipse farthest-corner at center, black 0%, transparent 70%)",
			maskConicGradient:  "conic-gradient(from 0deg, black 25%, transparent 100%)",
		}},
		{"side and colour", []ApplyProp{MaskBottomFrom(value.Hex("#0008")), MaskRightTo(value.Percent(60))}, map[maskGradient]string{
			maskBottomGradient: "linear-gradient(to bottom, #0008 0%, transparent 100%)",
			maskRightGradient:  "linear-gradient(to right, black 0%, transparent 60%)",
		}},
	}
	for _, c := range cases {
		want := resolvedMaskLayers(c.want)
		for _, order := range everyOrder(c.props) {
			got, valid := computedValue(order, "mask-image")
			if !valid || got != want {
				t.Errorf("%s: mask-image resolves to %q (valid %v), want %q", c.name, got, valid, want)
			}
			if composite, _ := computedValue(order, "mask-composite"); composite != "intersect" {
				t.Errorf("%s: mask-composite is %q, want intersect", c.name, composite)
			}
		}
	}
}
