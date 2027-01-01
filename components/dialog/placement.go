package dialog

import "github.com/raitucarp/gomix/components/ui"

// Placement is where a dialog sits in the viewport.
type Placement string

const (
	// PlacementCenter centres the dialog.
	PlacementCenter Placement = "center"
	// PlacementTop puts the dialog near the top of the viewport.
	PlacementTop Placement = "top"
)

// keyPlacement is the recipe key of the placement, data-placement.
const keyPlacement ui.VariantKey = "placement"
