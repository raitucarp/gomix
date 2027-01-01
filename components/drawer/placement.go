package drawer

import "github.com/raitucarp/gomix/components/ui"

// Placement is the edge of the viewport a drawer slides in from.
type Placement string

const (
	// PlacementStart is the edge where lines start: left in left-to-right
	// text.
	PlacementStart Placement = "start"
	// PlacementEnd is the edge where lines end: right in left-to-right
	// text.
	PlacementEnd    Placement = "end"
	PlacementTop    Placement = "top"
	PlacementBottom Placement = "bottom"
)

// keyPlacement is the recipe key of the placement, data-placement.
const keyPlacement ui.VariantKey = "placement"
