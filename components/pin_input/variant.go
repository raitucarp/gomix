package pin_input

// Variant is the look of a pin input.
type Variant string

const (
	// Outline draws a border around each cell.
	Outline Variant = "outline"
	// Subtle fills each cell with a muted background.
	Subtle Variant = "subtle"
	// Flushed draws only a line under each cell.
	Flushed Variant = "flushed"
)
