package slider

import "github.com/raitucarp/gomix/components/ui"

// keyMode is the recipe key telling a single-value slider from a range
// slider, set from the number of values.
const keyMode ui.VariantKey = "mode"

// The modes of a slider.
const (
	modeSingle = "single"
	modeRange  = "range"
)
