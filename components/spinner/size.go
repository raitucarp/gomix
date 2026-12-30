package spinner

// Size is a spinner size. SizeInherit follows the font size around it.
type Size string

const (
	SizeInherit Size = "inherit"
	SizeXs      Size = "xs"
	SizeSm      Size = "sm"
	SizeMd      Size = "md"
	SizeLg      Size = "lg"
	SizeXl      Size = "xl"
)

// Long names for the sizes above.
const (
	SizeExtraSmall = SizeXs
	SizeSmall      = SizeSm
	SizeMedium     = SizeMd
	SizeLarge      = SizeLg
	SizeExtraLarge = SizeXl
)
