package text

import "github.com/raitucarp/gomix/components/ui"

// Weight is the thickness of a text's letters.
type Weight string

const (
	WeightLight    Weight = "light"
	WeightNormal   Weight = "normal"
	WeightMedium   Weight = "medium"
	WeightSemibold Weight = "semibold"
	WeightBold     Weight = "bold"
)

// keyWeight is the variant key of the weight, rendered as data-weight.
const keyWeight ui.VariantKey = "weight"
