package native_select

// The parts of a native select, each a class and data-part on its element.
const (
	partField     = "field"
	partIndicator = "indicator"
	// partOption and partOptionGroup are the choices. They carry the
	// theme's surface and ink, since some browsers draw the open list on
	// white whatever the colour scheme when a choice has no background.
	partOption      = "option"
	partOptionGroup = "option-group"
)
