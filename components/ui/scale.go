package ui

import (
	"fmt"

	"github.com/raitucarp/gomix/theme"
)

// scaleKeys are the theme's colour keys for the 12 steps of a scale:
// 1-2 backgrounds, 3-5 component backgrounds, 6-8 borders, 9-10 solid
// fills, 11-12 text.
var scaleKeys = [13]int{0, 25, 50, 100, 200, 300, 400, 500, 600, 700, 800, 900, 950}

// step references step n of a colour scale; dark selects the scale's dark
// variant, e.g. step("blue", 9, true) is var(--color-blue-dark-700).
func step(color string, n int, dark bool) string {
	name := color
	if dark {
		name += "-dark"
	}
	return (&theme.Theme{}).UseVarKey(theme.Color, fmt.Sprintf("%s-%d", name, scaleKeys[n]))
}

// fixed references a colour that is the same in light and dark mode.
func fixed(color string) string {
	return (&theme.Theme{}).UseVarKey(theme.Color, color)
}
