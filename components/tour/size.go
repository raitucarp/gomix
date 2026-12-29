package tour

// Size is a tour size: how wide its steps are.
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
