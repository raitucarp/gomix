package icon

// Size is an icon size. SizeInherit, the default, follows the font size of
// the surrounding text.
type Size string

const (
	SizeInherit Size = "inherit"
	SizeXs      Size = "xs"
	SizeSm      Size = "sm"
	SizeMd      Size = "md"
	SizeLg      Size = "lg"
	SizeXl      Size = "xl"
	Size2xl     Size = "2xl"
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
