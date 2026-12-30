package heading

// Size is a heading size, from the theme's type scale.
type Size string

const (
	SizeXs  Size = "xs"
	SizeSm  Size = "sm"
	SizeMd  Size = "md"
	SizeLg  Size = "lg"
	SizeXl  Size = "xl"
	Size2xl Size = "2xl"
	Size3xl Size = "3xl"
	Size4xl Size = "4xl"
	Size5xl Size = "5xl"
	Size6xl Size = "6xl"
	Size7xl Size = "7xl"
)

// Long names for the sizes above.
const (
	SizeExtraSmall      = SizeXs
	SizeSmall           = SizeSm
	SizeMedium          = SizeMd
	SizeLarge           = SizeLg
	SizeExtraLarge      = SizeXl
	SizeExtraExtraLarge = Size2xl
	SizeThreeExtraLarge = Size3xl
	SizeFourExtraLarge  = Size4xl
	SizeFiveExtraLarge  = Size5xl
	SizeSixExtraLarge   = Size6xl
	SizeSevenExtraLarge = Size7xl
)
