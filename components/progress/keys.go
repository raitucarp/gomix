package progress

// Variant keys of the progress recipe, besides variant and size.
const (
	keyShape    VariantKey = "shape"
	keyStriped  VariantKey = "striped"
	keyAnimated VariantKey = "animated"
)

// tokenRange is the colour of the filled part of the bar, which
// stylesheet.css paints.
const tokenRange Token = "progress-range"
