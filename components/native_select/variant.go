package native_select

// Variant is the look of a native select.
type Variant string

const (
	// Outline draws a border around the select.
	Outline Variant = "outline"
	// Subtle fills the select with a muted background.
	Subtle Variant = "subtle"
	// Plain draws no border or background.
	Plain Variant = "plain"
	// Ghost draws a background only while the pointer is over it.
	Ghost Variant = "ghost"
)
