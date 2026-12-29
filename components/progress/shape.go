package progress

// Shape is the corners of a progress bar.
type Shape string

const (
	// ShapeRounded softens the corners; it is the default.
	ShapeRounded Shape = "rounded"
	// ShapeSquare keeps the corners sharp.
	ShapeSquare Shape = "square"
	// ShapeFull rounds the ends completely.
	ShapeFull Shape = "full"
)
