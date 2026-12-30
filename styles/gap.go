package styles

import (
	"github.com/raitucarp/gomix/value"
)

func Gap[Step SpacingStep](step Step) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(gapProp): spacing(step),
		}
	}
}

func GapBy(val value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(gapProp): val.Value(),
		}
	}
}

func GapX[Step SpacingStep](step Step) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(gapXProp): spacing(step),
		}
	}
}

func GapXBy(val value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(gapXProp): val.Value(),
		}
	}
}

func GapY[Step SpacingStep](step Step) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(gapYProp): spacing(step),
		}
	}
}

func GapYBy(val value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(gapYProp): val.Value(),
		}
	}
}
