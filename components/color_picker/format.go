package color_picker

// Format is how the picker writes the colour it submits and edits.
type Format string

const (
	// FormatHexadecimal writes "#rrggbb", with two more digits for alpha.
	FormatHexadecimal Format = "hex"
	// FormatRgb writes "rgb(r g b)", with "/ alpha" when translucent.
	FormatRgb Format = "rgb"
	// FormatHsl writes "hsl(h s% l%)", with "/ alpha" when translucent.
	FormatHsl Format = "hsl"
)
