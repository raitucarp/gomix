package styles

import (
	"strconv"

	"github.com/raitucarp/gomix/value"
)

// zoomProp is the zoom property: how much an element and its content are
// magnified, taking up the magnified space in the layout.
const zoomProp Prop = "zoom"

// Zoom magnifies the element to percent of its size: Zoom(125) is a
// quarter larger, Zoom(75) a quarter smaller.
func Zoom(percent int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(zoomProp): strconv.Itoa(percent) + "%"}
	}
}

// ZoomBy magnifies the element by any amount, as in ZoomBy(value.Number(1.1)).
func ZoomBy(val value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(zoomProp): val.Value()}
	}
}
