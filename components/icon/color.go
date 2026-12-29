package icon

// Color is the colour an icon is drawn in, chosen by role so that it follows
// the light or dark colour scheme.
type Color string

const (
	// ColorInherit draws the icon in the colour of the surrounding text.
	ColorInherit Color = "inherit"
	// ColorMuted draws the icon in the colour of secondary text.
	ColorMuted Color = "muted"
	// ColorSubtle draws the icon in the colour of placeholder text.
	ColorSubtle Color = "subtle"
	// ColorPalette draws the icon in the text colour of the palette in
	// effect.
	ColorPalette Color = "palette"
	// ColorError draws the icon in the colour of error messages.
	ColorError Color = "error"
	// ColorWarning draws the icon in the colour of warnings.
	ColorWarning Color = "warning"
	// ColorSuccess draws the icon in the colour of success messages.
	ColorSuccess Color = "success"
	// ColorInfo draws the icon in the colour of information messages.
	ColorInfo Color = "info"
)
