package checkbox_indicator

// Variant is the look of a checkbox indicator.
type Variant string

const (
	// Solid fills a checked box with the palette's solid colour.
	Solid Variant = "solid"
	// Outline draws a checked box's border and tick in the palette.
	Outline Variant = "outline"
	// Subtle tints the box with the palette and draws the tick in it.
	Subtle Variant = "subtle"
	// Plain draws the tick alone.
	Plain Variant = "plain"
	// Inverted draws the tick in the palette on a neutral box.
	Inverted Variant = "inverted"
)
