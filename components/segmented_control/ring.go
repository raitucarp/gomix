package segmented_control

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// The track's outline and the focus ring are rings, not box shadows of
// their own, so they draw together with the highlight's raised shadow.
var (
	// insetHairline outlines the track inside its edge.
	insetHairline = styles.InsetRing(value.Px(1))
	// insetHairlineColor is its colour.
	insetHairlineColor = styles.InsetRingColor(ui.TokenEdgeFaint)
	// focusRing marks the item whose radio has keyboard focus.
	focusRing = styles.Ring(value.Px(2))
	// focusRingColor is its colour.
	focusRingColor = styles.RingColor(ui.TokenPaletteHalo)
)
