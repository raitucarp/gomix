package textarea

// ResizeMode is the direction the user may drag to resize a textarea.
type ResizeMode string

const (
	// None keeps the textarea's size fixed.
	None ResizeMode = "none"
	// Vertical lets the user change its height.
	Vertical ResizeMode = "vertical"
	// Horizontal lets the user change its width.
	Horizontal ResizeMode = "horizontal"
	// Both lets the user change its height and width.
	Both ResizeMode = "both"
)
