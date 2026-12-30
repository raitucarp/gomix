package breadcrumb

// Variant is the look of a breadcrumb.
type Variant string

const (
	// Plain shows the links as muted text that darkens on hover.
	Plain Variant = "plain"
	// Underlined underlines the links in the palette's colour.
	Underlined Variant = "underline"
)
