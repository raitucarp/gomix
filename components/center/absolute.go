package center

import "github.com/raitucarp/gomix/components/ui"

// Axis is the direction an absolute center centres along, in the middle of
// its nearest positioned ancestor.
type Axis string

const (
	// AbsoluteBoth centres horizontally and vertically.
	AbsoluteBoth Axis = "both"
	// AbsoluteHorizontal centres horizontally only.
	AbsoluteHorizontal Axis = "horizontal"
	// AbsoluteVertical centres vertically only.
	AbsoluteVertical Axis = "vertical"
)

// keyAbsolute is the variant key of an absolute center.
const keyAbsolute ui.VariantKey = "absolute"

// Absolute takes the center out of the flow and positions it in the middle
// of its nearest positioned ancestor along axis, over the ancestor's other
// content, for overlays, badges and loading indicators. The ancestor needs
// Relative().
func (center *RootComponent) Absolute(axis Axis) *RootComponent {
	recipe.Set(center.element, keyAbsolute, string(axis))
	return center
}
