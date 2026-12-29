package password_input

// Variant is the look of a password input.
type Variant string

const (
	// Outline draws a border around the field.
	Outline Variant = "outline"
	// Subtle fills the field with a muted background.
	Subtle Variant = "subtle"
	// Flushed draws only a line under the field.
	Flushed Variant = "flushed"
)
