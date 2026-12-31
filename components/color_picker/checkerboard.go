package color_picker

import "strings"

// gradientStop is a colour at zero or more positions of a gradient.
type gradientStop struct {
	color     Value
	positions []Value
}

// Value renders the stop, e.g. "var(--gomix-surface) 0 50%".
func (stop gradientStop) Value() string {
	parts := []string{stop.color.Value()}
	for _, position := range stop.positions {
		parts = append(parts, position.Value())
	}
	return strings.Join(parts, " ")
}

// conicGradient is a conic-gradient() image made of stops.
type conicGradient []gradientStop

// Value renders the gradient.
func (gradient conicGradient) Value() string {
	stops := make([]string, len(gradient))
	for index, stop := range gradient {
		stops[index] = stop.Value()
	}
	return "conic-gradient(" + strings.Join(stops, ", ") + ")"
}

// checkerboard, as on a colour swatch, is the light and dark squares a translucent colour is
// painted over, one quarter of a tile each.
var checkerboard = conicGradient{
	{TokenSurfaceStrong, []Value{Percent(25)}},
	{TokenSurface, []Value{Number(0), Percent(50)}},
	{TokenSurfaceStrong, []Value{Number(0), Percent(75)}},
	{TokenSurface, []Value{Number(0)}},
}

// checkerboardTile is the size of one tile of four squares.
var checkerboardTile = ValuePx(8)
