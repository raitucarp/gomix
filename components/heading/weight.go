package heading

import "github.com/raitucarp/gomix/components/ui"

// Weight is the thickness of a heading's letters.
type Weight string

const (
	WeightNormal    Weight = "normal"
	WeightMedium    Weight = "medium"
	WeightSemibold  Weight = "semibold"
	WeightBold      Weight = "bold"
	WeightExtrabold Weight = "extrabold"
)

// keyWeight is the variant key of the weight, rendered as data-weight.
const keyWeight ui.VariantKey = "weight"
