package color_swatch

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// The hairline is a line inside the edge, so a part close to the page
// colour still shows its shape. It is an inset ring, so a focus ring or a
// shadow draws with it.
var (
	// hairline draws the line.
	hairline = styles.InsetRing(value.Px(1))
	// hairlineColor is its colour.
	hairlineColor = styles.InsetRingColor(ui.TokenEdge)
)
