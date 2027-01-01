package progress

import "github.com/raitucarp/gomix/components/ui"

// Variant keys of the progress recipe, besides variant and size.
const (
	keyShape    ui.VariantKey = "shape"
	keyStriped  ui.VariantKey = "striped"
	keyAnimated ui.VariantKey = "animated"
)

// tokenRange is the colour of the filled part of the bar, which
// stylesheet.css paints.
const tokenRange ui.Token = "progress-range"
