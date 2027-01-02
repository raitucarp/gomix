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

// GapPx sets a one-pixel gap between rows and columns.
func GapPx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(gapProp): "1px",
		}
	}
}

// GapXPx sets a one-pixel gap between columns.
func GapXPx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(gapXProp): "1px",
		}
	}
}

// GapYPx sets a one-pixel gap between rows.
func GapYPx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(gapYProp): "1px",
		}
	}
}
