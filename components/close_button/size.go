package close_button

// Size is a close button size.
type Size string

const (
	Size2xs Size = "2xs"
	SizeXs  Size = "xs"
	SizeSm  Size = "sm"
	SizeMd  Size = "md"
	SizeLg  Size = "lg"
	SizeXl  Size = "xl"
)

// Long names for the sizes above.
const (
	SizeExtraExtraSmall = Size2xs
	SizeExtraSmall      = SizeXs
	SizeSmall           = SizeSm
	SizeMedium          = SizeMd
	SizeLarge           = SizeLg
	SizeExtraLarge      = SizeXl
)
