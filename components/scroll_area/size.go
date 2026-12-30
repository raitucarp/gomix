package scroll_area

// Size is the width of a scroll area's scrollbar.
type Size string

const (
	// SizeSm draws a thin scrollbar, the default.
	SizeSm Size = "sm"
	// SizeMd draws the platform's regular scrollbar.
	SizeMd Size = "md"
)

// Long names for the sizes above.
const (
	SizeSmall  = SizeSm
	SizeMedium = SizeMd
)
