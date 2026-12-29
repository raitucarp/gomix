package code_block

// Variant is the look of a code block.
type Variant string

const (
	// Subtle tints the block and draws a border around it.
	Subtle Variant = "subtle"
	// Outline draws a border around the block on the page's background.
	Outline Variant = "outline"
	// Plain draws neither background nor border.
	Plain Variant = "plain"
)
