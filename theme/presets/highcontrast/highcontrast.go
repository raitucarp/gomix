//gomix:alias HighContrast

// Package highcontrast is a high-contrast theme preset: the default theme
// with every colour scale pushed to its ends, so text, borders and solid
// fills stand out as strongly as they can on the page's surfaces.
//
// Use it as the app theme for everyone:
//
//	gomix.Theme(highcontrast.Theme())
//
// or only for readers who ask their system for more contrast, keeping the
// usual colours for everyone else:
//
//	gomix.Theme(theme.Extend(theme.Default, highcontrast.WhenPreferred()...))
//
// Readers who turn on forced-colours mode (Windows High Contrast) get
// their own system colours instead; the component recipes keep working
// there without this preset.
package highcontrast

import "github.com/raitucarp/gomix/theme"

// Name is the name of the theme Theme returns.
const Name = "high-contrast"

// PrefersMoreContrast is the condition under which WhenPreferred applies.
const PrefersMoreContrast = "@media (prefers-contrast: more)"

// Theme returns the default theme with the high-contrast colours.
func Theme() *theme.Theme {
	return theme.Extend(theme.Default, append(Params(), theme.Rename(Name))...)
}

// Params returns the high-contrast colours as theme params, for layering
// onto another theme built on the Radix colour scales.
func Params() []theme.ThemeParam {
	var params []theme.ThemeParam
	for _, change := range changes() {
		params = append(params, theme.Variable(theme.Color, change.key, change.value))
	}
	return params
}

// WhenPreferred returns the high-contrast colours as params that apply
// only when the reader prefers more contrast.
func WhenPreferred() []theme.ThemeParam {
	var params []theme.ThemeParam
	for _, change := range changes() {
		params = append(params, theme.ConditionalVariable(PrefersMoreContrast, theme.Color, change.key, change.value))
	}
	return params
}
