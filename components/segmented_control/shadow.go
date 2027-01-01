package segmented_control

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/value"
	"strings"
)

// shadow is a box shadow: offsets, blur, spread and colour, optionally
// drawn inside the edge.
type shadow struct {
	inset              bool
	x, y, blur, spread value.Value
	color              value.Value
}

// Value renders the shadow, e.g. "0 1px 2px 0 var(--gomix-edge)".
func (line shadow) Value() string {
	parts := []string{line.x.Value(), line.y.Value(), line.blur.Value(), line.spread.Value(), line.color.Value()}
	if line.inset {
		parts = append([]string{"inset"}, parts...)
	}
	return strings.Join(parts, " ")
}

var (
	// insetHairline outlines the track inside its edge.
	insetHairline = shadow{inset: true, x: value.Number(0), y: value.Number(0), blur: value.Number(0), spread: value.Px(1), color: ui.TokenEdgeFaint}
	// raised lifts the highlight off the track.
	raised = shadow{x: value.Number(0), y: value.Px(1), blur: value.Px(2), spread: value.Number(0), color: ui.TokenEdge}
	// focusRing marks the item whose radio has keyboard focus.
	focusRing = shadow{x: value.Number(0), y: value.Number(0), blur: value.Number(0), spread: value.Px(2), color: ui.TokenPaletteHalo}
)
