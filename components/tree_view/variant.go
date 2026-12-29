package treeview

// Variant is the look of a tree view's selected item.
type Variant string

const (
	// Subtle fills the selected item with a soft tint.
	Subtle Variant = "subtle"
	// Solid fills the selected item with the palette's solid colour.
	Solid Variant = "solid"
)
