package listbox

// Variant is the look of a listbox.
type Variant string

const (
	// Subtle tints the selected options.
	Subtle Variant = "subtle"
	// Solid fills the selected options with the palette colour.
	Solid Variant = "solid"
	// Plain draws no box around the list.
	Plain Variant = "plain"
)
