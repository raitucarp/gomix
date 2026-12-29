package color_swatch

// Shape is the outline of a colour swatch.
type Shape string

const (
	// Square has sharp corners.
	Square Shape = "square"
	// Rounded has slightly rounded corners.
	Rounded Shape = "rounded"
	// Circle is round.
	Circle Shape = "circle"
)

// keyShape is the variant key that holds the shape.
const keyShape VariantKey = "shape"
