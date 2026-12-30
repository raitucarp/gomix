package link

// Variant is the look of a link.
type Variant string

const (
	// Plain underlines the link only while the pointer is over it.
	Plain Variant = "plain"
	// Underlined always underlines the link, for links within prose.
	Underlined Variant = "underlined"
)
