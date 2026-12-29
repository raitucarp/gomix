package text

// Size is a text size, from the theme's type scale.
type Size string

const (
	SizeXs  Size = "xs"
	SizeSm  Size = "sm"
	SizeMd  Size = "md"
	SizeLg  Size = "lg"
	SizeXl  Size = "xl"
	Size2xl Size = "2xl"
)

// Long names for the sizes above.
const (
	SizeExtraSmall      = SizeXs
	SizeSmall           = SizeSm
	SizeMedium          = SizeMd
	SizeLarge           = SizeLg
	SizeExtraLarge      = SizeXl
	SizeExtraExtraLarge = Size2xl
)
