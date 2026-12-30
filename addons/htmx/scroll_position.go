package htmx

// ScrollPosition is the edge of an element that a swap scrolls to.
type ScrollPosition string

const (
	// Top is the top edge.
	Top ScrollPosition = "top"
	// Bottom is the bottom edge.
	Bottom ScrollPosition = "bottom"
)
