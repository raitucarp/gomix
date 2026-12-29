package segmented_control

import "strings"

// shadow is a box shadow: offsets, blur, spread and colour, optionally
// drawn inside the edge.
type shadow struct {
	inset              bool
	x, y, blur, spread Value
	color              Value
}

// Value renders the shadow, e.g. "0 1px 2px 0 var(--gomix-border)".
func (line shadow) Value() string {
	parts := []string{line.x.Value(), line.y.Value(), line.blur.Value(), line.spread.Value(), line.color.Value()}
	if line.inset {
		parts = append([]string{"inset"}, parts...)
	}
	return strings.Join(parts, " ")
}

var (
	// insetHairline outlines the track inside its edge.
	insetHairline = shadow{inset: true, x: Number(0), y: Number(0), blur: Number(0), spread: ValuePx(1), color: TokenBorderSubtle}
	// raised lifts the highlight off the track.
	raised = shadow{x: Number(0), y: ValuePx(1), blur: ValuePx(2), spread: Number(0), color: TokenBorder}
	// focusRing marks the item whose radio has keyboard focus.
	focusRing = shadow{x: Number(0), y: Number(0), blur: Number(0), spread: ValuePx(2), color: TokenPaletteFocusRing}
)
