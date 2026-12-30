package combobox

// Variant is the look of a combobox's input.
type Variant string

const (
	// Outline draws a border around the input.
	Outline Variant = "outline"
	// Subtle fills the input with a muted background.
	Subtle Variant = "subtle"
	// Flushed draws only a line under the input.
	Flushed Variant = "flushed"
)
