package scroll_area

// Variant is when a scroll area shows its scrollbar.
type Variant string

const (
	// OnHover shows the scrollbar while the pointer is over the area or it
	// has focus, the default.
	OnHover Variant = "hover"
	// Always shows the scrollbar.
	Always Variant = "always"
)
