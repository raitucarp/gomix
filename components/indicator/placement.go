package indicator

import "github.com/raitucarp/gomix/components/ui"

// Placement is the corner or edge an indicator is pinned to. Start and end
// follow the text direction.
type Placement string

const (
	PlacementTopStart     Placement = "top-start"
	PlacementTopCenter    Placement = "top-center"
	PlacementTopEnd       Placement = "top-end"
	PlacementMiddleStart  Placement = "middle-start"
	PlacementMiddleCenter Placement = "middle-center"
	PlacementMiddleEnd    Placement = "middle-end"
	PlacementBottomStart  Placement = "bottom-start"
	PlacementBottomCenter Placement = "bottom-center"
	PlacementBottomEnd    Placement = "bottom-end"
)

// keyPlacement is the variant key of the placement.
const keyPlacement ui.VariantKey = "placement"
