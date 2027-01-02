package styles

import (
	"fmt"

	"github.com/raitucarp/gomix/value"
)

// Ring draws a solid ring around the element, 1px wide by default, in the
// ring colour, which defaults to the text colour. A plain number is taken
// as pixels: Ring(Number(2)) is ring-2. The ring is one of the box shadows,
// drawn over the shadow, and it widens by the ring offset, as in Tailwind
// CSS, so the offset shows as a gap between the element and the ring.
func Ring(val ...value.Value) ApplyProp {
	width := "1px"
	if len(val) > 0 {
		width = pixelsOf(val[0])
	}
	return setBoxShadow(ringShadowProp, fmt.Sprintf("0 0 0 calc(%s + var(%s, 0px)) var(%s, currentcolor)",
		width, ringOffsetWidthProp, ringColorProp))
}

// InsetRing draws a solid ring inside the element, 1px wide by default, in
// the inset ring colour, which defaults to the text colour. A plain number
// is taken as pixels: InsetRing(Number(2)) is inset-ring-2.
func InsetRing(val ...value.Value) ApplyProp {
	width := "1px"
	if len(val) > 0 {
		width = pixelsOf(val[0])
	}
	return setBoxShadow(insetRingShadowProp, fmt.Sprintf("inset 0 0 0 %s var(%s, currentcolor)", width, insetRingColorProp))
}
