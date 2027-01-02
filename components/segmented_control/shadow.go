package segmented_control

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/value"
	"strings"
)

// shadow is a box shadow: offsets, blur, spread and colour.
type shadow struct {
	x, y, blur, spread value.Value
	color              value.Value
}

// Value renders the shadow, e.g. "0 1px 2px 0 var(--gomix-edge)".
func (line shadow) Value() string {
	return strings.Join([]string{line.x.Value(), line.y.Value(), line.blur.Value(), line.spread.Value(), line.color.Value()}, " ")
}

// raised lifts the highlight off the track.
var raised = shadow{x: value.Number(0), y: value.Px(1), blur: value.Px(2), spread: value.Number(0), color: ui.TokenEdge}
