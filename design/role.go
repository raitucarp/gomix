package design

import (
	"fmt"

	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/theme"
)

// RoleValue is the colour a role takes in light and in dark mode; see
// FromScale, Color and LightDark.
type RoleValue struct {
	light, dark string
	// scale and key name the scale step the value comes from, if it does.
	scale string
	key   int
}

// FromScale takes a role's colour from step key (25 ... 950) of a scale,
// its light steps in light mode and its dark steps in dark mode.
func FromScale(scale string, key int) RoleValue {
	return RoleValue{
		light: theme.Default.UseVarKey(theme.Color, fmt.Sprintf("%s-%d", scale, key)),
		dark:  theme.Default.UseVarKey(theme.Color, fmt.Sprintf("%s-dark-%d", scale, key)),
		scale: scale,
		key:   key,
	}
}

// Color gives a role the same colour in both modes.
func Color(color string) RoleValue {
	return RoleValue{light: color, dark: color}
}

// LightDark gives a role one colour in light mode and another in dark.
func LightDark(light string, dark string) RoleValue {
	return RoleValue{light: light, dark: dark}
}

// in returns the value for light or dark mode.
func (role RoleValue) in(dark bool) string {
	if dark {
		return role.dark
	}
	return role.light
}

// roleSetting is a role and the colour it takes.
type roleSetting struct {
	token ui.Token
	value RoleValue
}

// Role sets the colour a semantic token plays, such as ui.TokenSurface
// (the page), ui.TokenInk (text) or ui.TokenEdge (borders), which every
// component reads.
func Role(token ui.Token, value RoleValue) Param {
	return paramFunction(func(parts *parts) {
		parts.roles = append(parts.roles, roleSetting{token: token, value: value})
	})
}

// DefaultPalette sets the palette components use where no element picks
// one, such as a scale ColorScale made.
func DefaultPalette(palette ui.Palette) Param {
	return paramFunction(func(parts *parts) {
		parts.defaultPalette = palette
	})
}
