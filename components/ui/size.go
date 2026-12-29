package ui

// ComponentSize is a component size, rendered as data-size.
type ComponentSize string

const (
	Size2xs ComponentSize = "2xs"
	SizeXs  ComponentSize = "xs"
	SizeSm  ComponentSize = "sm"
	SizeMd  ComponentSize = "md"
	SizeLg  ComponentSize = "lg"
	SizeXl  ComponentSize = "xl"
	Size2xl ComponentSize = "2xl"
)

// Long names for the Tailwind-style shortcut sizes above.
const (
	SizeExtraExtraSmall = Size2xs
	SizeExtraSmall      = SizeXs
	SizeSmall           = SizeSm
	SizeMedium          = SizeMd
	SizeLarge           = SizeLg
	SizeExtraLarge      = SizeXl
	SizeExtraExtraLarge = Size2xl
)
