package fieldset

// Size is a fieldset size: the size of its legend, texts and spacing.
type Size string

const (
	SizeSm Size = "sm"
	SizeMd Size = "md"
	SizeLg Size = "lg"
)

// Long names for the sizes above.
const (
	SizeSmall  = SizeSm
	SizeMedium = SizeMd
	SizeLarge  = SizeLg
)
