package separator

// Variant is the line style of a separator.
type Variant string

const (
	// Solid draws a continuous line, the default.
	Solid Variant = "solid"
	// Dashed draws a dashed line.
	Dashed Variant = "dashed"
	// Dotted draws a dotted line.
	Dotted Variant = "dotted"
)
