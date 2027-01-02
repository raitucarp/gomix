package styles

import (
	"fmt"

	"github.com/raitucarp/gomix/value"
)

// The logical inset properties of the block axis.
const (
	insetBlockStartProp Prop = "inset-block-start"
	insetBlockEndProp   Prop = "inset-block-end"
)

// InsetBlockStart places the element a step of the spacing scale from
// the start of the block axis (the top, in horizontal writing) of its containing block.
func InsetBlockStart[Step SpacingStep](step Step) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(insetBlockStartProp): spacing(step)}
	}
}

// NegInsetBlockStart sets the block-start inset to a negative step of the spacing scale.
func NegInsetBlockStart[Step SpacingStep](step Step) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(insetBlockStartProp): negativeSpacing(step)}
	}
}

// InsetBlockStartFraction sets the block-start inset to a fraction of the containing block.
func InsetBlockStartFraction(fraction float64) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(insetBlockStartProp): fmt.Sprintf("calc(%#v * 100%%)", fraction)}
	}
}

// NegInsetBlockStartFraction sets the block-start inset to a negative fraction of the
// containing block.
func NegInsetBlockStartFraction(fraction float64) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(insetBlockStartProp): fmt.Sprintf("calc(%#v * -100%%)", fraction)}
	}
}

// InsetBlockStartPx sets the block-start inset to one pixel.
func InsetBlockStartPx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(insetBlockStartProp): "1px"}
	}
}

// NegInsetBlockStartPx sets the block-start inset to minus one pixel.
func NegInsetBlockStartPx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(insetBlockStartProp): "-1px"}
	}
}

// InsetBlockStartFull sets the block-start inset to the whole containing block.
func InsetBlockStartFull() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(insetBlockStartProp): "100%"}
	}
}

// NegInsetBlockStartFull sets the block-start inset to minus the whole containing block.
func NegInsetBlockStartFull() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(insetBlockStartProp): "-100%"}
	}
}

// InsetBlockStartAuto lets the browser work out the block-start inset.
func InsetBlockStartAuto() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(insetBlockStartProp): "auto"}
	}
}

// InsetBlockStartBy sets the block-start inset to any length.
func InsetBlockStartBy(val value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(insetBlockStartProp): val.Value()}
	}
}

// InsetBlockEnd places the element a step of the spacing scale from
// the end of the block axis (the bottom, in horizontal writing) of its containing block.
func InsetBlockEnd[Step SpacingStep](step Step) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(insetBlockEndProp): spacing(step)}
	}
}

// NegInsetBlockEnd sets the block-end inset to a negative step of the spacing scale.
func NegInsetBlockEnd[Step SpacingStep](step Step) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(insetBlockEndProp): negativeSpacing(step)}
	}
}

// InsetBlockEndFraction sets the block-end inset to a fraction of the containing block.
func InsetBlockEndFraction(fraction float64) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(insetBlockEndProp): fmt.Sprintf("calc(%#v * 100%%)", fraction)}
	}
}

// NegInsetBlockEndFraction sets the block-end inset to a negative fraction of the
// containing block.
func NegInsetBlockEndFraction(fraction float64) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(insetBlockEndProp): fmt.Sprintf("calc(%#v * -100%%)", fraction)}
	}
}

// InsetBlockEndPx sets the block-end inset to one pixel.
func InsetBlockEndPx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(insetBlockEndProp): "1px"}
	}
}

// NegInsetBlockEndPx sets the block-end inset to minus one pixel.
func NegInsetBlockEndPx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(insetBlockEndProp): "-1px"}
	}
}

// InsetBlockEndFull sets the block-end inset to the whole containing block.
func InsetBlockEndFull() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(insetBlockEndProp): "100%"}
	}
}

// NegInsetBlockEndFull sets the block-end inset to minus the whole containing block.
func NegInsetBlockEndFull() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(insetBlockEndProp): "-100%"}
	}
}

// InsetBlockEndAuto lets the browser work out the block-end inset.
func InsetBlockEndAuto() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(insetBlockEndProp): "auto"}
	}
}

// InsetBlockEndBy sets the block-end inset to any length.
func InsetBlockEndBy(val value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(insetBlockEndProp): val.Value()}
	}
}
