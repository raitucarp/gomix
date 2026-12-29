package avatar

// Variant is the look of an avatar's fallback.
type Variant string

const (
	// Solid fills the avatar with the palette's strongest colour.
	Solid Variant = "solid"
	// Subtle tints the avatar with a light shade of the palette.
	Subtle Variant = "subtle"
	// Outline draws the palette's border around the avatar.
	Outline Variant = "outline"
)
