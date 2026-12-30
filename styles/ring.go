package styles

import (
	"fmt"

	"github.com/raitucarp/gomix/value"
)

// The ring and the inset ring are box shadows kept in their own custom
// properties and drawn together, as in Tailwind CSS, so an element can have
// both. Their colors default to the text color.
var (
	noShadow    = "0 0 #0000"
	ringShadows = fmt.Sprintf("var(%s, %s), var(%s, %s)",
		insetRingShadowProp, noShadow, ringShadowProp, noShadow)
)

// Ring draws a solid ring around the element, 1px wide by default. A plain
// number is taken as pixels: Ring(Number(2)) is ring-2.
func Ring(val ...value.Value) ApplyProp {
	width := "1px"
	if len(val) > 0 {
		width = pixelsOf(val[0])
	}
	shadow := fmt.Sprintf("0 0 0 %s var(%s, currentcolor)", width, ringColorProp)
	return func(s *Style) StyleProp {
		return &Properties{
			string(ringShadowProp): shadow,
			string(boxShadowProp):  ringShadows,
		}
	}
}

// InsetRing draws a solid ring inside the element, 1px wide by default. A
// plain number is taken as pixels: InsetRing(Number(2)) is inset-ring-2.
func InsetRing(val ...value.Value) ApplyProp {
	width := "1px"
	if len(val) > 0 {
		width = pixelsOf(val[0])
	}
	shadow := fmt.Sprintf("inset 0 0 0 %s var(%s, currentcolor)", width, insetRingColorProp)
	return func(s *Style) StyleProp {
		return &Properties{
			string(insetRingShadowProp): shadow,
			string(boxShadowProp):       ringShadows,
		}
	}
}
