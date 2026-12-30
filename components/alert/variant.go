package alert

// Variant is the look of an alert.
type Variant string

const (
	// Subtle tints the alert with its palette; it is the default.
	Subtle Variant = "subtle"
	// Surface tints the alert and gives it a soft border.
	Surface Variant = "surface"
	// Outline draws a border and no fill.
	Outline Variant = "outline"
	// Solid fills the alert with its palette's solid colour.
	Solid Variant = "solid"
)
