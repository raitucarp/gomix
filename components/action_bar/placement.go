package action_bar

import "github.com/raitucarp/gomix/components/ui"

// Placement is where along the bottom of the page the bar sits.
type Placement string

const (
	// PlacementBottom centres the bar.
	PlacementBottom Placement = "bottom"
	// PlacementBottomStart puts the bar at the start corner.
	PlacementBottomStart Placement = "bottom-start"
	// PlacementBottomEnd puts the bar at the end corner.
	PlacementBottomEnd Placement = "bottom-end"
)

// keyPlacement is the variant key of the placement.
const keyPlacement ui.VariantKey = "placement"
