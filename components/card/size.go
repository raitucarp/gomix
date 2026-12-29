package card

// Size is a card size: how much space surrounds its content.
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
