package calendar

// Variant is the look of a calendar's chosen days.
type Variant string

const (
	// Solid fills chosen days with the palette's solid colour.
	Solid Variant = "solid"
	// Subtle fills chosen days with a soft tint.
	Subtle Variant = "subtle"
	// Outline rings chosen days with the palette's colour.
	Outline Variant = "outline"
)
