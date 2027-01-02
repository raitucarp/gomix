package styles

import "github.com/raitucarp/gomix/value"

// The logical scroll margin properties of the block axis.
const (
	scrollMarginBlockStartProp Prop = "scroll-margin-block-start"
	scrollMarginBlockEndProp   Prop = "scroll-margin-block-end"
)

// ScrollMarginBlockStart keeps a step of the spacing scale free at the start of the block axis (the top, in horizontal writing)
// when the element is scrolled into view.
func ScrollMarginBlockStart[Step SpacingStep](step Step) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(scrollMarginBlockStartProp): spacing(step)}
	}
}

// NegScrollMarginBlockStart sets the block-start scroll margin to a negative step of the spacing
// scale.
func NegScrollMarginBlockStart[Step SpacingStep](step Step) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(scrollMarginBlockStartProp): negativeSpacing(step)}
	}
}

// ScrollMarginBlockStartPx sets the block-start scroll margin to one pixel.
func ScrollMarginBlockStartPx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(scrollMarginBlockStartProp): "1px"}
	}
}

// NegScrollMarginBlockStartPx sets the block-start scroll margin to minus one pixel.
func NegScrollMarginBlockStartPx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(scrollMarginBlockStartProp): "-1px"}
	}
}

// ScrollMarginBlockStartBy sets the block-start scroll margin to any length.
func ScrollMarginBlockStartBy(val value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(scrollMarginBlockStartProp): val.Value()}
	}
}

// ScrollMarginBlockEnd keeps a step of the spacing scale free at the end of the block axis (the bottom, in horizontal writing)
// when the element is scrolled into view.
func ScrollMarginBlockEnd[Step SpacingStep](step Step) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(scrollMarginBlockEndProp): spacing(step)}
	}
}

// NegScrollMarginBlockEnd sets the block-end scroll margin to a negative step of the spacing
// scale.
func NegScrollMarginBlockEnd[Step SpacingStep](step Step) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(scrollMarginBlockEndProp): negativeSpacing(step)}
	}
}

// ScrollMarginBlockEndPx sets the block-end scroll margin to one pixel.
func ScrollMarginBlockEndPx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(scrollMarginBlockEndProp): "1px"}
	}
}

// NegScrollMarginBlockEndPx sets the block-end scroll margin to minus one pixel.
func NegScrollMarginBlockEndPx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(scrollMarginBlockEndProp): "-1px"}
	}
}

// ScrollMarginBlockEndBy sets the block-end scroll margin to any length.
func ScrollMarginBlockEndBy(val value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(scrollMarginBlockEndProp): val.Value()}
	}
}
