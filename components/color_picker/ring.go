package color_picker

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// The rings of the picker are rings, not box shadows of their own, so they
// follow a part's rounded corners and draw over its shadow.
var (
	// focusRing draws the ring a focused thumb, field or button shows.
	focusRing = styles.Ring(value.Px(1))
	// focusRingColor is its colour.
	focusRingColor = styles.RingColor(ui.TokenPaletteHalo)
	// thumbEdge draws the light ring around a thumb, so it shows on any
	// colour; a focused thumb shows the focus ring in its place.
	thumbEdge = styles.Ring(value.Px(2))
	// thumbEdgeColor is its colour.
	thumbEdgeColor = styles.RingColor(ui.TokenSurface)
)

// RoundedFull writes calc(infinity+1px), which browsers reject for want of
// spaces around the plus sign, so the picker rounds its parts itself.
var (
	// roundedPill rounds the ends of a slider.
	roundedPill = styles.Rounded(value.Px(9999.0))
	// circle rounds a thumb into a circle.
	circle = styles.Rounded(value.Percent(50))
)
