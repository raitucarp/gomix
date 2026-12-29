package theming

// appTheme is the default theme with the Open Props preset layered on top,
// Open Props' font weights, easings and animations in place of gomix's own
// (OpenPropsAliases), and the brand palette. ThemeExtend copies the
// default theme, so nothing else changes.
func appTheme() AppParam {
	parameters := append(OpenPropsParams(), OpenPropsAliases()...)
	parameters = append(parameters, brandPalette()...)
	return Theme(ThemeExtend(ThemeDefault, parameters...))
}
