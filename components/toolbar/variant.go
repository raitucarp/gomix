package toolbar

// Variant is the look of a toolbar.
type Variant string

const (
	// Outline draws a border around the toolbar, the default.
	Outline Variant = "outline"
	// Subtle tints the toolbar's background.
	Subtle Variant = "subtle"
	// Plain draws no border or background.
	Plain Variant = "plain"
)
