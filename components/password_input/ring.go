package password_input

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// The focus ring is a ring, not a box shadow of its own, so it draws over
// the field's shadow instead of replacing it, following its rounded corners.
var (
	// focusRing draws the ring a focused field or button shows.
	focusRing = styles.Ring(value.Px(1))
	// focusRingColor is its colour.
	focusRingColor = styles.RingColor(ui.TokenPaletteHalo)
	// errorRingColor is its colour on a focused invalid field.
	errorRingColor = styles.RingColor(ui.TokenEdgeError)
)
