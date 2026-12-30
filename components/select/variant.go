package selectbox

// Variant is the look of a select's field.
type Variant string

const (
	// Outline draws a border around the field.
	Outline Variant = "outline"
	// Subtle fills the field with a muted background.
	Subtle Variant = "subtle"
	// Ghost draws nothing until the field is hovered or open.
	Ghost Variant = "ghost"
)
