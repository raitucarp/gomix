package color_swatch

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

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
const keyShape ui.VariantKey = "shape"

// circle rounds a swatch into a circle. RoundedFull writes
// calc(infinity+1px), which browsers reject for want of spaces around the
// plus sign, and the Rounded shape hides the Rounded utility here, so the
// start and end corners are rounded separately.
var circle = []styles.ApplyProp{styles.RoundedS(value.Percent(50)), styles.RoundedE(value.Percent(50))}
