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
