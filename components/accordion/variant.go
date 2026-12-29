package accordion

// Variant is the look of an accordion.
type Variant string

const (
	// Outline separates the items with lines.
	Outline Variant = "outline"
	// Subtle tints the open item.
	Subtle Variant = "subtle"
	// Enclosed draws a box around the accordion.
	Enclosed Variant = "enclosed"
	// Plain draws no lines or boxes.
	Plain Variant = "plain"
)
