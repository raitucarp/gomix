package styles

import "testing"

// TestFontSmoothingMatchesTailwind checks the font smoothing utilities, and
// their misspelt names kept for older code, against Tailwind CSS.
func TestFontSmoothingMatchesTailwind(t *testing.T) {
	const antialiased = ".c{-moz-osx-font-smoothing:grayscale;-webkit-font-smoothing:antialiased}"
	const subpixel = ".c{-moz-osx-font-smoothing:auto;-webkit-font-smoothing:auto}"
	for _, c := range []struct {
		name string
		prop ApplyProp
		want string
	}{
		{"Antialiased()", Antialiased(), antialiased},
		{"Antialiazed()", Antialiazed(), antialiased},
		{"SubpixelAntialiased()", SubpixelAntialiased(), subpixel},
		{"SubPixelAntialiazed()", SubPixelAntialiazed(), subpixel},
	} {
		if css := renderCSS(t, ".c", c.prop); css != c.want {
			t.Errorf("%s:\n got %s\nwant %s", c.name, css, c.want)
		}
	}
}
