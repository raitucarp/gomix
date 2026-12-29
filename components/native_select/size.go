package native_select

// Size is a native select size: its height, padding and text size.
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

// sizes lists every size, for the recipe.
var sizes = []Size{SizeXs, SizeSm, SizeMd, SizeLg, SizeXl}
