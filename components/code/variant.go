package code

// Variant is the look of a code chip.
type Variant string

const (
	// Solid fills the chip with the palette's strong colour.
	Solid Variant = "solid"
	// Subtle tints the chip with the palette's light colour.
	Subtle Variant = "subtle"
	// Outline draws a border in the palette's colour.
	Outline Variant = "outline"
	// Surface tints the chip and draws a border.
	Surface Variant = "surface"
	// Plain colours only the text.
	Plain Variant = "plain"
)
