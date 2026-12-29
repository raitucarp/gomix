package prose

// Size is the size of a prose's body text; everything inside scales with
// it.
type Size string

const (
	SizeSm Size = "sm"
	SizeMd Size = "md"
	SizeLg Size = "lg"
	SizeXl Size = "xl"
)

// Long names for the sizes above.
const (
	SizeSmall      = SizeSm
	SizeMedium     = SizeMd
	SizeLarge      = SizeLg
	SizeExtraLarge = SizeXl
)
