package command

// Variant is the look of a command palette.
type Variant string

const (
	// Outline draws a border around the palette.
	Outline Variant = "outline"
	// Elevated lifts the palette with a shadow and no border, as in a
	// dialog.
	Elevated Variant = "elevated"
	// Plain draws neither border nor shadow, for palettes inside another
	// surface.
	Plain Variant = "plain"
)
