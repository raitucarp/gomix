package menu

// Variant is how a menu marks the item under focus.
type Variant string

const (
	// Subtle tints the focused item.
	Subtle Variant = "subtle"
	// Solid fills the focused item with the menu's palette.
	Solid Variant = "solid"
)
