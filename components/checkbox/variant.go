package checkbox

// Variant is the look of a checkbox.
type Variant string

const (
	// Solid fills the ticked box with the palette colour.
	Solid Variant = "solid"
	// Outline keeps the ticked box empty, with a coloured border and tick.
	Outline Variant = "outline"
	// Subtle tints the box and colours the tick.
	Subtle Variant = "subtle"
)
