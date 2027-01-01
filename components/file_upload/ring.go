package file_upload

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/value"
	"strings"
)

// ring is a box shadow that draws a line just outside an element's edge,
// used as the focus ring so it follows the element's rounded corners.
type ring struct {
	width value.Value
	color value.Value
}

// Value renders the shadow, e.g. "0 0 0 1px var(--gomix-palette-halo)".
func (line ring) Value() string {
	return strings.Join([]string{"0", "0", "0", line.width.Value(), line.color.Value()}, " ")
}

// focusRing is the ring a focused drop area or button shows.
var focusRing = ring{width: value.Px(1), color: ui.TokenPaletteHalo}

// errorRing is the ring a focused invalid drop area shows.
var errorRing = ring{width: value.Px(1), color: ui.TokenEdgeError}
