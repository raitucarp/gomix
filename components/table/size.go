package table

// Size is a table size: how much space surrounds each cell's content.
type Size string

const (
	SizeSm Size = "sm"
	SizeMd Size = "md"
	SizeLg Size = "lg"
)

// Long names for the sizes above.
const (
	SizeSmall  = SizeSm
	SizeMedium = SizeMd
	SizeLarge  = SizeLg
)
