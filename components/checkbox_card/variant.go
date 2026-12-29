package checkbox_card

// Variant is the look of a checkbox card.
type Variant string

const (
	// Outline outlines the selected card in the palette colour.
	Outline Variant = "outline"
	// Surface tints the selected card.
	Surface Variant = "surface"
	// Subtle fills every card, and the selected one with the palette.
	Subtle Variant = "subtle"
	// Solid fills the selected card with the palette colour.
	Solid Variant = "solid"
)
