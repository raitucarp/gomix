package wrap

// Justify places each line's children along it and shares out the space
// left over.
type Justify string

const (
	// Start packs children at the start of each line, the default.
	Start Justify = "start"
	// Center packs children in the middle of each line.
	Center Justify = "center"
	// End packs children at the end of each line.
	End Justify = "end"
	// Between puts the space between children, none at the edges.
	Between Justify = "between"
	// Around puts equal space around each child.
	Around Justify = "around"
	// Evenly puts equal space between children and at the edges.
	Evenly Justify = "evenly"
)
