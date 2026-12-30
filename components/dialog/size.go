package dialog

// Size is how wide a dialog is.
type Size string

const (
	SizeXs Size = "xs"
	SizeSm Size = "sm"
	SizeMd Size = "md"
	SizeLg Size = "lg"
	SizeXl Size = "xl"
	// SizeCover fills the viewport but for a margin.
	SizeCover Size = "cover"
	// SizeFull fills the viewport.
	SizeFull Size = "full"
)

// Long names for the sizes above.
const (
	SizeExtraSmall = SizeXs
	SizeSmall      = SizeSm
	SizeMedium     = SizeMd
	SizeLarge      = SizeLg
	SizeExtraLarge = SizeXl
)
