package image

// Shape is the outline of an image's frame.
type Shape string

const (
	// ShapeSquare keeps sharp corners.
	ShapeSquare Shape = "square"
	// ShapeRounded rounds the corners.
	ShapeRounded Shape = "rounded"
	// ShapeCircle makes the image round, or a pill if it is not square.
	ShapeCircle Shape = "circle"
)
