package color_swatch

// Shape is the outline of a colour swatch.
type Shape string

const (
	// Square has sharp corners.
	Square Shape = "square"
	// Rounded has slightly rounded corners.
	Rounded Shape = "rounded"
	// Circle is round.
	Circle Shape = "circle"
)

// keyShape is the variant key that holds the shape.
const keyShape VariantKey = "shape"

// circle rounds a swatch into a circle. RoundedFull writes
// calc(infinity+1px), which browsers reject for want of spaces around the
// plus sign, and the Rounded shape hides the Rounded utility here, so the
// start and end corners are rounded separately.
var circle = []ApplyProp{RoundedS(Percent(50)), RoundedE(Percent(50))}
