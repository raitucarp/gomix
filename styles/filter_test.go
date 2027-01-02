package styles

import (
	"testing"

	"github.com/raitucarp/gomix/value"
)

// TestFiltersMatchTailwind checks the filters that take no value and the
// hue rotations against the CSS Tailwind CSS v4 writes.
func TestFiltersMatchTailwind(t *testing.T) {
	cases := []struct {
		name string
		prop ApplyProp
		want string
	}{
		{"Grayscale()", Grayscale(), ".c{filter:grayscale(100%)}"},
		{"Grayscale(50)", Grayscale(50), ".c{filter:grayscale(50%)}"},
		{"Invert()", Invert(), ".c{filter:invert(100%)}"},
		{"Sepia()", Sepia(), ".c{filter:sepia(100%)}"},
		{"HueRotate(90)", HueRotate(90), ".c{filter:hue-rotate(90deg)}"},
		{"HueRotate(-45)", HueRotate(-45), ".c{filter:hue-rotate(calc(45deg * -1))}"},
		{"HueRotate(0.5)", HueRotate(0.5), ".c{filter:hue-rotate(0.5deg)}"},
		{"HueRotate(Literal)", HueRotate(value.Literal("0.5turn")), ".c{filter:hue-rotate(0.5turn)}"},
		{"BackdropGrayscale()", BackdropGrayscale(), ".c{backdrop-filter:grayscale(100%)}"},
		{"BackdropInvert()", BackdropInvert(), ".c{backdrop-filter:invert(100%)}"},
		{"BackdropSepia()", BackdropSepia(), ".c{backdrop-filter:sepia(100%)}"},
		{"BackdropHueRotate(-15)", BackdropHueRotate(-15), ".c{backdrop-filter:hue-rotate(calc(15deg * -1))}"},
		{"BackdropHueRotate(2.5)", BackdropHueRotate(2.5), ".c{backdrop-filter:hue-rotate(2.5deg)}"},
	}
	for _, c := range cases {
		if css := renderCSS(t, ".c", c.prop); css != c.want {
			t.Errorf("%s:\n got %s\nwant %s", c.name, css, c.want)
		}
	}
}
