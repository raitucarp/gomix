package styles

import "github.com/raitucarp/gomix/value"

// The logical margin properties of the block axis.
const (
	marginBlockStartProp Prop = "margin-block-start"
	marginBlockEndProp   Prop = "margin-block-end"
)

// MarginBlockStart sets the margin at the start of the block axis (the top, in horizontal writing) to a step of the spacing scale.
func MarginBlockStart[Step SpacingStep](step Step) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(marginBlockStartProp): spacing(step)}
	}
}

// NegMarginBlockStart sets the block-start margin to a negative step of the spacing scale.
func NegMarginBlockStart[Step SpacingStep](step Step) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(marginBlockStartProp): negativeSpacing(step)}
	}
}

// MarginBlockStartAuto sets the block-start margin to auto, taking up the free space.
func MarginBlockStartAuto() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(marginBlockStartProp): "auto"}
	}
}

// MarginBlockStartPx sets the block-start margin to one pixel.
func MarginBlockStartPx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(marginBlockStartProp): "1px"}
	}
}

// NegMarginBlockStartPx sets the block-start margin to minus one pixel.
func NegMarginBlockStartPx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(marginBlockStartProp): "-1px"}
	}
}

// MarginBlockStartBy sets the block-start margin to any length.
func MarginBlockStartBy(val value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(marginBlockStartProp): val.Value()}
	}
}

// MarginBlockEnd sets the margin at the end of the block axis (the bottom, in horizontal writing) to a step of the spacing scale.
func MarginBlockEnd[Step SpacingStep](step Step) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(marginBlockEndProp): spacing(step)}
	}
}

// NegMarginBlockEnd sets the block-end margin to a negative step of the spacing scale.
func NegMarginBlockEnd[Step SpacingStep](step Step) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(marginBlockEndProp): negativeSpacing(step)}
	}
}

// MarginBlockEndAuto sets the block-end margin to auto, taking up the free space.
func MarginBlockEndAuto() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(marginBlockEndProp): "auto"}
	}
}

// MarginBlockEndPx sets the block-end margin to one pixel.
func MarginBlockEndPx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(marginBlockEndProp): "1px"}
	}
}

// NegMarginBlockEndPx sets the block-end margin to minus one pixel.
func NegMarginBlockEndPx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(marginBlockEndProp): "-1px"}
	}
}

// MarginBlockEndBy sets the block-end margin to any length.
func MarginBlockEndBy(val value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(marginBlockEndProp): val.Value()}
	}
}
