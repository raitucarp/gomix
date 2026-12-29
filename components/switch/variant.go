package switchcontrol

// Variant is the look of a switch.
type Variant string

const (
	// Solid fills the track with the palette colour while on.
	Solid Variant = "solid"
	// Raised draws a slim track under a larger, shadowed thumb.
	Raised Variant = "raised"
)
