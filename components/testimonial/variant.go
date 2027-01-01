package testimonial

// Variant is the look of a testimonial.
type Variant string

const (
	// Outline draws a border around the testimonial.
	Outline Variant = "outline"
	// Subtle tints the testimonial's background.
	Subtle Variant = "subtle"
	// Plain draws neither, for a testimonial on its own in a section.
	Plain Variant = "plain"
)
