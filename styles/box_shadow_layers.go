package styles

import (
	"fmt"
	"strings"

	"github.com/raitucarp/gomix/constants"
)

// The box shadows of the utilities, as in Tailwind CSS: the shadow, the
// inset shadow, the ring, the inset ring and the ring offset each keep
// their shadow in a custom property, and every one of them draws all five,
// so an element can have them together, set in any order and across
// variants. The first drawn is on top: the inset shadow, the inset ring,
// the ring offset, the ring and then the shadow, so a focus ring shows over
// a shadow. A shadow not set is none. The properties are registered in the
// utility base, so an element never takes its parent's shadows.
var (
	noShadow   = "0 0 #0000"
	boxShadows = strings.Join([]string{
		shadowLayer(insetShadowLayerProp),
		shadowLayer(insetRingShadowProp),
		shadowLayer(ringOffsetShadowProp),
		shadowLayer(ringShadowProp),
		shadowLayer(shadowLayerProp),
	}, ", ")
)

// shadowLayer reads one of the box shadows, none when not set.
func shadowLayer(layer Prop) string {
	return fmt.Sprintf("var(%s, %s)", layer, noShadow)
}

// setBoxShadow sets one of the box shadows, and draws them all.
func setBoxShadow(layer Prop, shadow string) ApplyProp {
	return setBoxShadowOf(layer, func(*Style) string { return shadow })
}

// setBoxShadowOf sets one of the box shadows to what shadow writes with
// the style's theme, and draws them all.
func setBoxShadowOf(layer Prop, shadow func(s *Style) string) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(layer):         shadow(s),
			string(boxShadowProp): boxShadows,
		}
	}
}

// themeShadowOf writes the shadow of a size of the theme, such as sm, with
// each of its colours replaced by the colour property color when an
// element sets it, as Tailwind CSS writes shadow-sm. The theme gives the
// shape of the shadow; when it has no fixed value for the size, such as
// one dark mode changes, the shadow is its variable, and keeps its colours.
func themeShadowOf(s *Style, namespace constants.ThemeNamespace, size string, color Prop, rewrite func(string, Prop) string) string {
	if shadow, found := s.theme.FixedValue(namespace, size); found {
		return rewrite(shadow, color)
	}
	return s.theme.UseVarKey(namespace, size)
}

// shadowOfTheme sets the shadow to a size of the theme.
func shadowOfTheme(size string) ApplyProp {
	return setBoxShadowOf(shadowLayerProp, func(s *Style) string {
		return themeShadowOf(s, themeShadow, size, shadowColorProp, shadowsColoredBy)
	})
}

// insetShadowOfTheme sets the inset shadow to a size of the theme.
func insetShadowOfTheme(namespace constants.ThemeNamespace, size string) ApplyProp {
	return setBoxShadowOf(insetShadowLayerProp, func(s *Style) string {
		return themeShadowOf(s, namespace, size, insetShadowColorProp, insetShadowsColoredBy)
	})
}
