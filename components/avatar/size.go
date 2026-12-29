package avatar

// Size is an avatar size. SizeFull fills the avatar's container.
type Size string

const (
	Size2xs  Size = "2xs"
	SizeXs   Size = "xs"
	SizeSm   Size = "sm"
	SizeMd   Size = "md"
	SizeLg   Size = "lg"
	SizeXl   Size = "xl"
	Size2xl  Size = "2xl"
	SizeFull Size = "full"
)

// Long names for the sizes above.
const (
	SizeExtraExtraSmall = Size2xs
	SizeExtraSmall      = SizeXs
	SizeSmall           = SizeSm
	SizeMedium          = SizeMd
	SizeLarge           = SizeLg
	SizeExtraLarge      = SizeXl
	SizeExtraExtraLarge = Size2xl
)
