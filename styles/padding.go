package styles

import (
	"github.com/raitucarp/gomix/value"
)

func P[Step SpacingStep](step Step) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(paddingProp): spacing(step),
		}
	}
}

func PPx(number int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(paddingProp): "1px",
		}
	}
}

func PBy(val value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(paddingProp): val.Value(),
		}
	}
}

func Px[Step SpacingStep](step Step) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(paddingInlineProp): spacing(step),
		}
	}
}

func PxPx(number int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(paddingInlineProp): "1px",
		}
	}
}

func PxBy(val value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(paddingInlineProp): val.Value(),
		}
	}
}

func Py[Step SpacingStep](step Step) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(paddingBlockProp): spacing(step),
		}
	}
}

func PyPx(number int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(paddingBlockProp): "1px",
		}
	}
}

func PyBy(val value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(paddingBlockProp): val.Value(),
		}
	}
}

func Ps[Step SpacingStep](step Step) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(paddingInlineStartProp): spacing(step),
		}
	}
}

func PsPx(number int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(paddingInlineStartProp): "1px",
		}
	}
}

func PsBy(val value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(paddingInlineStartProp): val.Value(),
		}
	}
}

func Pe[Step SpacingStep](step Step) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(paddingInlineEndProp): spacing(step),
		}
	}
}

func PePx(number int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(paddingInlineEndProp): "1px",
		}
	}
}

func PeBy(val value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(paddingInlineEndProp): val.Value(),
		}
	}
}

func Pt[Step SpacingStep](step Step) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(paddingTopProp): spacing(step),
		}
	}
}

func PtPx(number int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(paddingTopProp): "1px",
		}
	}
}

func PtBy(val value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(paddingTopProp): val.Value(),
		}
	}
}

func Pr[Step SpacingStep](step Step) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(paddingRightProp): spacing(step),
		}
	}
}

func PrPx(number int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(paddingRightProp): "1px",
		}
	}
}

func PrBy(val value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(paddingRightProp): val.Value(),
		}
	}
}

func Pb[Step SpacingStep](step Step) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(paddingBottomProp): spacing(step),
		}
	}
}

func PbPx(number int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(paddingBottomProp): "1px",
		}
	}
}

func PbBy(val value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(paddingBottomProp): val.Value(),
		}
	}
}

func Pl[Step SpacingStep](step Step) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(paddingLeftProp): spacing(step),
		}
	}
}

func PlPx(number int) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(paddingLeftProp): "1px",
		}
	}
}

func PlBy(val value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(paddingLeftProp): val.Value(),
		}
	}
}
