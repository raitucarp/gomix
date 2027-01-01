package call_to_action

// Variant is the look of a call to action.
type Variant string

const (
	// Solid fills the band with the palette's strongest colour.
	Solid Variant = "solid"
	// Subtle tints the band with a light shade of the palette.
	Subtle Variant = "subtle"
	// Outline draws the palette's border around the band.
	Outline Variant = "outline"
)
