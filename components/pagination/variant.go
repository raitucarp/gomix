package pagination

// Variant is the look of the current page among the others.
type Variant string

const (
	// Solid fills the current page with the palette's colour.
	Solid Variant = "solid"
	// Outline draws a border around the current page.
	Outline Variant = "outline"
	// Subtle tints the current page.
	Subtle Variant = "subtle"
)
