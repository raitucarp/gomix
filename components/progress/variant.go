package progress

// Variant is the look of a progress bar.
type Variant string

const (
	// Outline draws the track in the page's muted gray; it is the default.
	Outline Variant = "outline"
	// Subtle tints the track with the palette.
	Subtle Variant = "subtle"
)
