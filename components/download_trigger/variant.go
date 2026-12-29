package download_trigger

// Variant is the look of a download trigger.
type Variant string

const (
	// Solid fills the button with the palette's solid colour.
	Solid Variant = "solid"
	// Subtle tints the button with the palette.
	Subtle Variant = "subtle"
	// Surface tints the button and rings it with a soft border.
	Surface Variant = "surface"
	// Outline draws a border and no fill.
	Outline Variant = "outline"
	// Ghost shows no fill until the pointer is over it.
	Ghost Variant = "ghost"
	// Plain is text in the palette's colour.
	Plain Variant = "plain"
)
