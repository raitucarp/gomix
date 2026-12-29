package close_button

// Variant is the look of a close button.
type Variant string

const (
	// Ghost shows no fill until the pointer is over it; it is the default.
	Ghost Variant = "ghost"
	// Subtle tints the button with the palette.
	Subtle Variant = "subtle"
	// Outline draws a border and no fill.
	Outline Variant = "outline"
	// Solid fills the button with the palette's solid colour.
	Solid Variant = "solid"
	// Plain is the glyph in the palette's colour.
	Plain Variant = "plain"
)
