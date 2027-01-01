package color_picker

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/value"
	"strings"
)

// insetShadow is a box shadow drawn inside an element's edge.
type insetShadow struct {
	spread value.Value
	color  value.Value
}

// Value renders the shadow, e.g. "inset 0 0 0 1px var(--gomix-edge)".
func (shadow insetShadow) Value() string {
	return strings.Join([]string{"inset", "0", "0", "0", shadow.spread.Value(), shadow.color.Value()}, " ")
}

// hairline is a line inside the edge, so a swatch or track close to the page colour
// still shows its shape.
var hairline = insetShadow{spread: value.Px(1), color: ui.TokenEdge}
