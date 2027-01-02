package data_grid

import "github.com/raitucarp/gomix/components/table"

// Variant is the look of a grid's table, as a table's.
type Variant = table.Variant

const (
	// Line draws a line under each row.
	Line = table.Line
	// Outline also draws a border round the table and tints its header.
	Outline = table.Outline
)

// Size is how much space surrounds each cell's content, as a table's.
type Size = table.Size

const (
	SizeSm = table.SizeSm
	SizeMd = table.SizeMd
	SizeLg = table.SizeLg
)

// Long names for the sizes above.
const (
	SizeSmall  = SizeSm
	SizeMedium = SizeMd
	SizeLarge  = SizeLg
)
