package styles

import "github.com/raitucarp/gomix/value"

// The logical scroll padding properties of the block axis.
const (
	scrollPaddingBlockStartProp Prop = "scroll-padding-block-start"
	scrollPaddingBlockEndProp   Prop = "scroll-padding-block-end"
)

// ScrollPaddingBlockStart keeps a step of the spacing scale free at the start of the block axis (the top, in horizontal writing)
// of a scroller when it snaps or scrolls to a child.
func ScrollPaddingBlockStart[Step SpacingStep](step Step) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(scrollPaddingBlockStartProp): spacing(step)}
	}
}

// ScrollPaddingBlockStartPx sets the block-start scroll padding to one pixel.
func ScrollPaddingBlockStartPx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(scrollPaddingBlockStartProp): "1px"}
	}
}

// ScrollPaddingBlockStartBy sets the block-start scroll padding to any length.
func ScrollPaddingBlockStartBy(val value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(scrollPaddingBlockStartProp): val.Value()}
	}
}

// ScrollPaddingBlockEnd keeps a step of the spacing scale free at the end of the block axis (the bottom, in horizontal writing)
// of a scroller when it snaps or scrolls to a child.
func ScrollPaddingBlockEnd[Step SpacingStep](step Step) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(scrollPaddingBlockEndProp): spacing(step)}
	}
}

// ScrollPaddingBlockEndPx sets the block-end scroll padding to one pixel.
func ScrollPaddingBlockEndPx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(scrollPaddingBlockEndProp): "1px"}
	}
}

// ScrollPaddingBlockEndBy sets the block-end scroll padding to any length.
func ScrollPaddingBlockEndBy(val value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(scrollPaddingBlockEndProp): val.Value()}
	}
}
