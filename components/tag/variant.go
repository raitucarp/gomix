package tag

// Variant is the look of a tag.
type Variant string

const (
	// Subtle tints the tag with a light shade of the palette.
	Subtle Variant = "subtle"
	// Solid fills the tag with the palette's strongest colour.
	Solid Variant = "solid"
	// Outline draws the palette's border around the tag.
	Outline Variant = "outline"
	// Surface tints the tag and draws a soft border around it.
	Surface Variant = "surface"
)
