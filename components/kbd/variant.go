package kbd

// Variant is the look of a key.
type Variant string

const (
	// Raised draws a key cap with a thicker bottom edge.
	Raised Variant = "raised"
	// Solid fills the key with the palette's strong colour.
	Solid Variant = "solid"
	// Subtle tints the key with the palette's light colour.
	Subtle Variant = "subtle"
	// Outline draws a border in the palette's colour.
	Outline Variant = "outline"
	// Surface tints the key and draws a border.
	Surface Variant = "surface"
	// Plain colours only the text.
	Plain Variant = "plain"
)
