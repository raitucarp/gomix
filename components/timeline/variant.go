package timeline

// Variant is the look of a timeline's indicators.
type Variant string

const (
	// Solid fills each indicator with the palette's strongest colour.
	Solid Variant = "solid"
	// Subtle tints each indicator with a light shade of the palette.
	Subtle Variant = "subtle"
	// Outline draws a ring around each indicator.
	Outline Variant = "outline"
	// Plain draws the indicator's content with no circle behind it.
	Plain Variant = "plain"
)
