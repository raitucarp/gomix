package color_picker

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
	"strings"
)

// ring is a box shadow that draws a line just outside an element's edge,
// used as the focus ring so it follows the element's rounded corners.
type ring struct {
	width value.Value
	color value.Value
}

// Value renders the shadow, e.g. "0 0 0 1px var(--gomix-palette-halo)".
func (line ring) Value() string {
	return strings.Join([]string{"0", "0", "0", line.width.Value(), line.color.Value()}, " ")
}

// focusRing is the ring a focused thumb, field or button shows.
var focusRing = ring{width: value.Px(1), color: ui.TokenPaletteHalo}

// thumbEdge is the light ring around a thumb, so it shows on any colour.
var thumbEdge = ring{width: value.Px(2), color: ui.TokenSurface}

// RoundedFull writes calc(infinity+1px), which browsers reject for want of
// spaces around the plus sign, so the picker rounds its parts itself.
var (
	// roundedPill rounds the ends of a slider.
	roundedPill = styles.Rounded(value.Px(9999.0))
	// circle rounds a thumb into a circle.
	circle = styles.Rounded(value.Percent(50))
)
