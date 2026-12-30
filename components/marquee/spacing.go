package marquee

// Spacing is the space between a marquee's items.
type Spacing string

const (
	SpacingSm Spacing = "sm"
	SpacingMd Spacing = "md"
	SpacingLg Spacing = "lg"
	SpacingXl Spacing = "xl"
)

// Long names for the spacings above.
const (
	SpacingSmall      = SpacingSm
	SpacingMedium     = SpacingMd
	SpacingLarge      = SpacingLg
	SpacingExtraLarge = SpacingXl
)
