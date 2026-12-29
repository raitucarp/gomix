package badge

// Variant is the look of a badge.
type Variant string

const (
	// Solid fills the badge with the palette's strongest colour.
	Solid Variant = "solid"
	// Subtle tints the badge with a light shade of the palette.
	Subtle Variant = "subtle"
	// Outline draws the palette's border around the label.
	Outline Variant = "outline"
	// Surface tints the badge and draws a soft border around it.
	Surface Variant = "surface"
	// Plain colours only the label.
	Plain Variant = "plain"
)
