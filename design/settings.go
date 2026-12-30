package design

import "github.com/raitucarp/gomix/theme"

// Base sets the theme a design system starts from, such as an openprops
// preset; without it, a design system starts from gomix's default theme.
func Base(base *theme.Theme) Param {
	return paramFunction(func(parts *parts) {
		parts.base = base
	})
}

// Settings adds theme settings to a design system: fonts, spacing, radii,
// shadows, breakpoints, easing and any other variable, as the theme
// package's params set them.
func Settings(params ...theme.ThemeParam) Param {
	return paramFunction(func(parts *parts) {
		parts.themeParams = append(parts.themeParams, params...)
	})
}
