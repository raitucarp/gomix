package slider

// Variant is the look of a slider.
type Variant string

const (
	// Outline draws a light thumb ringed in the palette colour.
	Outline Variant = "outline"
	// Solid fills the thumb with the palette colour.
	Solid Variant = "solid"
)
