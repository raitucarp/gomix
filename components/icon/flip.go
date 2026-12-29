package icon

// Flip mirrors an icon.
type Flip string

const (
	// FlipHorizontal mirrors the icon left to right.
	FlipHorizontal Flip = "horizontal"
	// FlipVertical mirrors the icon top to bottom.
	FlipVertical Flip = "vertical"
	// FlipBoth mirrors the icon both ways.
	FlipBoth Flip = "both"
)
