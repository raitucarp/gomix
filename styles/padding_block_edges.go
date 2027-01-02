package styles

import "github.com/raitucarp/gomix/value"

// The logical padding properties of the block axis.
const (
	paddingBlockStartProp Prop = "padding-block-start"
	paddingBlockEndProp   Prop = "padding-block-end"
)

// PaddingBlockStart pads the start of the block axis (the top, in horizontal writing) by a step of the
// spacing scale.
func PaddingBlockStart[Step SpacingStep](step Step) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(paddingBlockStartProp): spacing(step)}
	}
}

// PaddingBlockStartPx sets the block-start padding to one pixel.
func PaddingBlockStartPx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(paddingBlockStartProp): "1px"}
	}
}

// PaddingBlockStartBy sets the block-start padding to any length.
func PaddingBlockStartBy(val value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(paddingBlockStartProp): val.Value()}
	}
}

// PaddingBlockEnd pads the end of the block axis (the bottom, in horizontal writing) by a step of the
// spacing scale.
func PaddingBlockEnd[Step SpacingStep](step Step) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(paddingBlockEndProp): spacing(step)}
	}
}

// PaddingBlockEndPx sets the block-end padding to one pixel.
func PaddingBlockEndPx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(paddingBlockEndProp): "1px"}
	}
}

// PaddingBlockEndBy sets the block-end padding to any length.
func PaddingBlockEndBy(val value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(paddingBlockEndProp): val.Value()}
	}
}
