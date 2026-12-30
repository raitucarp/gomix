package styles

import (
	"github.com/raitucarp/gomix/value"
)

func M[Step SpacingStep](step Step) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(marginProp): spacing(step),
		}
	}
}

func NegM[Step SpacingStep](step Step) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(marginProp): negativeSpacing(step),
		}
	}
}

func MAuto() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(marginProp): "auto",
		}
	}
}

func MPx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(marginProp): "1px",
		}
	}
}

func NegMPx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(marginProp): "-1px",
		}
	}
}

func MBy(val value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(marginProp): val.Value(),
		}
	}
}

func Mx[Step SpacingStep](step Step) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(marginInlineProp): spacing(step),
		}
	}
}

func NegMx[Step SpacingStep](step Step) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(marginInlineProp): negativeSpacing(step),
		}
	}
}

func MxAuto() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(marginInlineProp): "auto",
		}
	}
}

func MxPx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(marginInlineProp): "1px",
		}
	}
}

func NegMxPx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(marginInlineProp): "-1px",
		}
	}
}

func MxBy(val value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(marginInlineProp): val.Value(),
		}
	}
}

func My[Step SpacingStep](step Step) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(marginBlockProp): spacing(step),
		}
	}
}

func NegMy[Step SpacingStep](step Step) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(marginBlockProp): negativeSpacing(step),
		}
	}
}

func MyAuto() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(marginBlockProp): "auto",
		}
	}
}

func MyPx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(marginBlockProp): "1px",
		}
	}
}

func NegMyPx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(marginBlockProp): "-1px",
		}
	}
}

func MyBy(val value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(marginBlockProp): val.Value(),
		}
	}
}

func Ms[Step SpacingStep](step Step) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(marginInlineStartProp): spacing(step),
		}
	}
}

func NegMs[Step SpacingStep](step Step) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(marginInlineStartProp): negativeSpacing(step),
		}
	}
}

func MsAuto() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(marginInlineStartProp): "auto",
		}
	}
}

func MsPx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(marginInlineStartProp): "1px",
		}
	}
}

func NegMsPx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(marginInlineStartProp): "-1px",
		}
	}
}

func MsBy(val value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(marginInlineStartProp): val.Value(),
		}
	}
}

func Me[Step SpacingStep](step Step) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(marginInlineEndProp): spacing(step),
		}
	}
}

func NegMe[Step SpacingStep](step Step) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(marginInlineEndProp): negativeSpacing(step),
		}
	}
}

func MeAuto() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(marginInlineEndProp): "auto",
		}
	}
}

func MePx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(marginInlineEndProp): "1px",
		}
	}
}

func NegMePx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(marginInlineEndProp): "-1px",
		}
	}
}

func MeBy(val value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(marginInlineEndProp): val.Value(),
		}
	}
}

func Mt[Step SpacingStep](step Step) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(marginTopProp): spacing(step),
		}
	}
}

func NegMt[Step SpacingStep](step Step) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(marginTopProp): negativeSpacing(step),
		}
	}
}

func MtAuto() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(marginTopProp): "auto",
		}
	}
}

func MtPx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(marginTopProp): "1px",
		}
	}
}

func NegMtPx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(marginTopProp): "-1px",
		}
	}
}

func MtBy(val value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(marginTopProp): val.Value(),
		}
	}
}

func Mr[Step SpacingStep](step Step) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(marginRightProp): spacing(step),
		}
	}
}

func NegMr[Step SpacingStep](step Step) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(marginRightProp): negativeSpacing(step),
		}
	}
}

func MrAuto() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(marginRightProp): "auto",
		}
	}
}

func MrPx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(marginRightProp): "1px",
		}
	}
}

func NegMrPx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(marginRightProp): "-1px",
		}
	}
}

func MrBy(val value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(marginRightProp): val.Value(),
		}
	}
}

func Mb[Step SpacingStep](step Step) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(marginBottomProp): spacing(step),
		}
	}
}

func NegMb[Step SpacingStep](step Step) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(marginBottomProp): negativeSpacing(step),
		}
	}
}

func MbAuto() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(marginBottomProp): "auto",
		}
	}
}

func MbPx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(marginBottomProp): "1px",
		}
	}
}

func NegMbPx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(marginBottomProp): "-1px",
		}
	}
}

func MbBy(val value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(marginBottomProp): val.Value(),
		}
	}
}

func Ml[Step SpacingStep](step Step) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(marginLeftProp): spacing(step),
		}
	}
}

func NegMl[Step SpacingStep](step Step) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(marginLeftProp): negativeSpacing(step),
		}
	}
}

func MlAuto() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(marginLeftProp): "auto",
		}
	}
}

func MlPx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(marginLeftProp): "1px",
		}
	}
}

func NegMlPx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(marginLeftProp): "-1px",
		}
	}
}

func MlBy(val value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(marginLeftProp): val.Value(),
		}
	}
}

// TODO: Space-X and Space-Y
