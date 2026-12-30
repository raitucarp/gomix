package radio_indicator

// Variant is the look of a radio indicator.
type Variant string

const (
	// Solid fills a checked circle with the palette's solid colour.
	Solid Variant = "solid"
	// Subtle tints the circle with the palette and draws the dot in it.
	Subtle Variant = "subtle"
	// Outline draws a checked circle's border and a larger dot in the
	// palette.
	Outline Variant = "outline"
	// Inverted draws the dot in the palette on a neutral circle.
	Inverted Variant = "inverted"
)
