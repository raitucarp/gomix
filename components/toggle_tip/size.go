package toggle_tip

// Size is how large a toggle tip's button and text are.
type Size string

const (
	SizeXs Size = "xs"
	SizeSm Size = "sm"
	SizeMd Size = "md"
	SizeLg Size = "lg"
)

// Long names for the sizes above.
const (
	SizeExtraSmall = SizeXs
	SizeSmall      = SizeSm
	SizeMedium     = SizeMd
	SizeLarge      = SizeLg
)
