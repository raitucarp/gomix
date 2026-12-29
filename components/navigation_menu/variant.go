package navigationmenu

// Variant is the look of a navigation menu.
type Variant string

const (
	// Subtle shades the hovered and open entries and tints the current
	// link.
	Subtle Variant = "subtle"
	// Solid fills the open trigger and the current link with the palette's
	// colour.
	Solid Variant = "solid"
	// Plain only colours the text.
	Plain Variant = "plain"
)
