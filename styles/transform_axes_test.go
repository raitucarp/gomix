package styles

import (
	"strings"
	"testing"
)

// TestTransformAxesCombine checks that rotate, skew, scale and border
// spacing keep each axis in its own custom property, so axes set apart
// combine instead of reading variables nothing defines.
func TestTransformAxesCombine(t *testing.T) {
	transform := "transform:var(--rotate-x,) var(--rotate-y,) var(--rotate-z,) var(--skew-x,) var(--skew-y,)"
	cases := []struct {
		name string
		prop ApplyProp
		want []string
	}{
		{"RotateX(45)", RotateX(45), []string{"--rotate-x:rotateX(45deg)", transform}},
		{"RotateY(-30)", RotateY(-30), []string{"--rotate-y:rotateY(calc(30deg * -1))", transform}},
		{"RotateZ(2.5)", RotateZ(2.5), []string{"--rotate-z:rotateZ(2.5deg)", transform}},
		{"Skew(3)", Skew(3), []string{"--skew-x:skewX(3deg)", "--skew-y:skewY(3deg)", transform}},
		{"SkewY(2.5)", SkewY(2.5), []string{"--skew-y:skewY(2.5deg)", transform}},
		{"TransformCpu()", TransformCpu(), []string{transform}},
		{"Scale(-50)", Scale(-50), []string{"--scale-x:calc(50% * -1)", "--scale-y:calc(50% * -1)", "scale:var(--scale-x, 1) var(--scale-y, 1)"}},
		{"ScaleX(150)", ScaleX(150), []string{"--scale-x:150%", "scale:var(--scale-x, 1) var(--scale-y, 1)"}},
		{"ScaleZ(2.5)", ScaleZ(2.5), []string{"--scale-z:2.5%", "scale:var(--scale-x, 1) var(--scale-y, 1) var(--scale-z, 1)"}},
		{"BorderSpacingY(2)", BorderSpacingY(2), []string{
			"--border-spacing-y:calc(var(--spacing) * 2)",
			"border-spacing:var(--border-spacing-x, 0) var(--border-spacing-y, 0)",
		}},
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
