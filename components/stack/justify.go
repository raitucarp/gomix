package stack

// Justify places children along the stack's axis and shares out the space
// left over.
type Justify string

const (
	// Start packs children at the start.
	Start Justify = "start"
	// Center packs children in the middle.
	Center Justify = "center"
	// End packs children at the end.
	End Justify = "end"
	// Between puts the space between children, none at the edges.
	Between Justify = "between"
	// Around puts equal space around each child.
	Around Justify = "around"
	// Evenly puts equal space between children and at the edges.
	Evenly Justify = "evenly"
)
