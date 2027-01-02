package styles

import "github.com/raitucarp/gomix/value"

// The logical border width properties of the block axis.
const (
	borderBlockStartWidthProp Prop = "border-block-start-width"
	borderBlockEndWidthProp   Prop = "border-block-end-width"
)

// BorderBlockStart draws a border at the start of the block axis (the top, in horizontal writing): one pixel wide,
// or as wide as width, as in BorderBlockStart(value.Px(2)).
func BorderBlockStart(width ...value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(borderBlockStartWidthProp): propWidthValue(width...)}
	}
}

// BorderBlockEnd draws a border at the end of the block axis (the bottom, in horizontal writing): one pixel wide,
// or as wide as width, as in BorderBlockEnd(value.Px(2)).
func BorderBlockEnd(width ...value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(borderBlockEndWidthProp): propWidthValue(width...)}
	}
}
