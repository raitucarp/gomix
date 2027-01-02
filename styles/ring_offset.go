package styles

import (
	"fmt"

	"github.com/raitucarp/gomix/value"
)

// RingOffset sets the gap between the element and its ring, filled with
// the ring offset colour, white by default, as in Tailwind CSS. A plain
// number is taken as pixels: RingOffset(Number(2)) is ring-offset-2. The
// offset is one of the box shadows, so it draws under the ring and over the
// shadow, whatever order they are set in.
func RingOffset(val value.Value) ApplyProp {
	width := pixelsOf(val)
	return func(s *Style) StyleProp {
		return &Properties{
			string(ringOffsetWidthProp):  width,
			string(ringOffsetShadowProp): ringOffsetShadow,
			string(boxShadowProp):        boxShadows,
		}
	}
}

// ringOffsetShadow draws the ring offset: a solid ring as wide as the
// offset, in the ring offset colour.
var ringOffsetShadow = fmt.Sprintf("0 0 0 var(%s, 0px) var(%s, #fff)", ringOffsetWidthProp, ringOffsetColorProp)

// RingOffsetColor sets the colour of the gap between the element and its
// ring.
func RingOffsetColor(val value.Value) ApplyProp {
	return setRingOffsetColor(func(*Style) string { return val.Value() })
}

func RingOffsetInherit() ApplyProp {
	return setRingOffsetColor(func(*Style) string { return "inherit" })
}

func RingOffsetCurrent() ApplyProp {
	return setRingOffsetColor(func(*Style) string { return "currentColor" })
}

func RingOffsetTransparent() ApplyProp {
	return setRingOffsetColor(func(*Style) string { return "transparent" })
}

func RingOffsetBlack() ApplyProp {
	return setRingOffsetColor(func(s *Style) string { return s.theme.UseVarKey(themeColor, "black") })
}

func RingOffsetWhite() ApplyProp {
	return setRingOffsetColor(func(s *Style) string { return s.theme.UseVarKey(themeColor, "white") })
}

// setRingOffsetColor sets the ring offset colour to what color writes with
// the style's theme.
func setRingOffsetColor(color func(s *Style) string) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(ringOffsetColorProp): color(s)}
	}
}
