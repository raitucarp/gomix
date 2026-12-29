package highlight

// Variant is the look of the matches.
type Variant string

const (
	// Subtle tints the background with the palette's light colour.
	Subtle Variant = "subtle"
	// Solid fills the background with the palette's strong colour.
	Solid Variant = "solid"
	// TextOnly colours and thickens the letters, with no background.
	TextOnly Variant = "text-only"
	// Plain keeps the surrounding text's look.
	Plain Variant = "plain"
)
