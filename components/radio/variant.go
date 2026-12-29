package radio

// Variant is the look of a radio.
type Variant string

const (
	// Solid fills the selected circle with the palette colour.
	Solid Variant = "solid"
	// Outline keeps the selected circle empty, with a coloured ring and dot.
	Outline Variant = "outline"
	// Subtle tints the circle and colours the dot.
	Subtle Variant = "subtle"
)
