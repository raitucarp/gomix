package table

// Variant is the look of a table.
type Variant string

const (
	// Line draws a line under each row.
	Line Variant = "line"
	// Outline also draws a border around the table and tints its header.
	Outline Variant = "outline"
)
