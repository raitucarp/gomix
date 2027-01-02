package styles

import "fmt"

// paletteStep sets a property to a step of a colour scale of the theme:
// paletteStep(string(colorProp), "emerald", 500) writes
// color: var(--color-emerald-500).
func paletteStep(property string, scale string, step int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			property: s.theme.UseVarKey(themeColor, paletteKey(scale, step)),
		}
	}
}

// paletteKey names a step of a colour scale among the theme's colours:
// paletteKey("emerald", 500) is "emerald-500".
func paletteKey(scale string, step int) string {
	return fmt.Sprintf("%s-%d", scale, step)
}

// paletteColor is a step of a colour scale of the theme written as a CSS
// colour, var(--color-blue-500), for utilities that take a colour among
// other kinds of values, such as the mask stops.
type paletteColor struct {
	variable string
}

func (color *paletteColor) Value() string { return color.variable }

// maskPaletteStop gives a mask gradient utility a colour stop that is a step
// of a colour scale: maskPaletteStop(MaskLinearFrom, "blue", 500) is
// MaskLinearFrom with var(--color-blue-500).
func maskPaletteStop(utility func(val any) ApplyProp, scale string, step int) ApplyProp {
	return func(s *Style) StyleProp {
		color := &paletteColor{variable: s.theme.UseVarKey(themeColor, paletteKey(scale, step))}
		return utility(color)(s)
	}
}
