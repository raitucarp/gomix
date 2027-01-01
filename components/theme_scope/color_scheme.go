package themescope

import "github.com/raitucarp/gomix/components/ui"

// ColorScheme is the colour scheme a scope forces on its subtree.
type ColorScheme string

const (
	// ColorSchemeLight forces light mode.
	ColorSchemeLight ColorScheme = "light"
	// ColorSchemeDark forces dark mode.
	ColorSchemeDark ColorScheme = "dark"
)

// keyColorScheme is the variant key ColorScheme sets.
const keyColorScheme ui.VariantKey = "color-scheme"

// dark reports whether the scheme is dark.
func (scheme ColorScheme) dark() bool { return scheme == ColorSchemeDark }

// other is the opposite scheme.
func (scheme ColorScheme) other() ColorScheme {
	if scheme.dark() {
		return ColorSchemeLight
	}
	return ColorSchemeDark
}
