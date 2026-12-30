package blockquote

// Variant is the look of a quotation.
type Variant string

const (
	// Subtle draws a light bar in the palette's colour along its start.
	Subtle Variant = "subtle"
	// Solid draws a strong bar in the palette's colour along its start.
	Solid Variant = "solid"
	// Plain draws no bar.
	Plain Variant = "plain"
)
