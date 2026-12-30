package file_upload

import "strings"

// ring is a box shadow that draws a line just outside an element's edge,
// used as the focus ring so it follows the element's rounded corners.
type ring struct {
	width Value
	color Value
}

// Value renders the shadow, e.g. "0 0 0 1px var(--gomix-palette-focus-ring)".
func (line ring) Value() string {
	return strings.Join([]string{"0", "0", "0", line.width.Value(), line.color.Value()}, " ")
}

// focusRing is the ring a focused drop area or button shows.
var focusRing = ring{width: ValuePx(1), color: TokenPaletteFocusRing}

// errorRing is the ring a focused invalid drop area shows.
var errorRing = ring{width: ValuePx(1), color: TokenBorderError}
