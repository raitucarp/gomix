package container

// Size is the widest a container gets.
type Size string

const (
	// SizeSm caps the width at 48rem, for reading.
	SizeSm Size = "sm"
	// SizeMd caps the width at 64rem.
	SizeMd Size = "md"
	// SizeLg caps the width at 80rem.
	SizeLg Size = "lg"
	// SizeXl caps the width at 90rem, the default.
	SizeXl Size = "xl"
)

// Long names for the sizes above.
const (
	SizeSmall      = SizeSm
	SizeMedium     = SizeMd
	SizeLarge      = SizeLg
	SizeExtraLarge = SizeXl
)
