package progress

// Size is a progress bar size: the bar's thickness and the text's size.
type Size string

const (
	SizeXs Size = "xs"
	SizeSm Size = "sm"
	SizeMd Size = "md"
	SizeLg Size = "lg"
	SizeXl Size = "xl"
)

// Long names for the sizes above.
const (
	SizeExtraSmall = SizeXs
	SizeSmall      = SizeSm
	SizeMedium     = SizeMd
	SizeLarge      = SizeLg
	SizeExtraLarge = SizeXl
)
