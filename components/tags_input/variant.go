package tags_input

// Variant is the look of a tags input.
type Variant string

const (
	// Outline draws a border around the control.
	Outline Variant = "outline"
	// Subtle fills the control with a muted background.
	Subtle Variant = "subtle"
	// Flushed draws only a line under the control.
	Flushed Variant = "flushed"
)
