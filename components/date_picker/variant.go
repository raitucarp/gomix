package datepicker

// Variant is the look of a date picker.
type Variant string

const (
	// Outline draws a border around the date inputs.
	Outline Variant = "outline"
	// Subtle fills the inputs with a muted background.
	Subtle Variant = "subtle"
	// Flushed draws only a line under the date inputs.
	Flushed Variant = "flushed"
)
