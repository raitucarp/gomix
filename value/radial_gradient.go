package value

import "strings"

// RadialGradientValue is a radial-gradient() image: colours spreading from
// a point in an ellipse.
type RadialGradientValue struct {
	width, height Value
	x, y          Value
	stops         []Value
}

// RadialGradient spreads its colour stops from the centre of the box to its
// farthest corner; Size and At change the ellipse and where it starts.
func RadialGradient(stops ...Value) *RadialGradientValue {
	return &RadialGradientValue{stops: stops}
}

// Size sets the ellipse's horizontal and vertical radii.
func (gradient *RadialGradientValue) Size(width Value, height Value) *RadialGradientValue {
	gradient.width, gradient.height = width, height
	return gradient
}

// At sets the ellipse's centre, from the box's top left corner.
func (gradient *RadialGradientValue) At(x Value, y Value) *RadialGradientValue {
	gradient.x, gradient.y = x, y
	return gradient
}

func (gradient *RadialGradientValue) Value() string {
	var shape []string
	if gradient.width != nil && gradient.height != nil {
		shape = append(shape, gradient.width.Value(), gradient.height.Value())
	}
	if gradient.x != nil && gradient.y != nil {
		shape = append(shape, "at", gradient.x.Value(), gradient.y.Value())
	}
	parts := []string{}
	if len(shape) > 0 {
		parts = append(parts, strings.Join(shape, " "))
	}
	for _, stop := range gradient.stops {
		parts = append(parts, stop.Value())
	}
	return "radial-gradient(" + strings.Join(parts, ", ") + ")"
}

// ColorStopValue is a colour stop of a gradient: a colour and where it
// sits along the gradient.
type ColorStopValue struct {
	color, position Value
}

// ColorStop places color at position along a gradient, such as
// ColorStop(Hex("#0EA5E9"), Percent(40)).
func ColorStop(color Value, position Value) *ColorStopValue {
	return &ColorStopValue{color: color, position: position}
}

func (stop *ColorStopValue) Value() string {
	return stop.color.Value() + " " + stop.position.Value()
}

// Transparent is the transparent colour, the usual end of a gradient that
// fades out.
func Transparent() *LiteralValue {
	return Literal("transparent")
}
