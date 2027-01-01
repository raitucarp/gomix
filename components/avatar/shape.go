package avatar

import "github.com/raitucarp/gomix/components/ui"

// Shape is the outline of an avatar.
type Shape string

const (
	// ShapeFull makes the avatar a circle.
	ShapeFull Shape = "full"
	// ShapeRounded rounds the corners of a square.
	ShapeRounded Shape = "rounded"
	// ShapeSquare keeps sharp corners, for organisations and products.
	ShapeSquare Shape = "square"
)

// keyShape is the variant key of the shape.
const keyShape ui.VariantKey = "shape"
