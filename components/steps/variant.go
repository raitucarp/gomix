package steps

// Variant is the look of the step indicators.
type Variant string

const (
	// Solid fills completed steps with the palette's colour and rings the
	// current one.
	Solid Variant = "solid"
	// Subtle tints the steps instead.
	Subtle Variant = "subtle"
)
