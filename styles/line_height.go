package styles

import (
	"github.com/raitucarp/gomix/value"
)

func LeadingNone() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(lineHeightProp): "1",
		}
	}
}

func Leading[Step SpacingStep](step Step) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(lineHeightProp): spacing(step),
		}
	}
}

func LeadingBy(val value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(lineHeightProp): val.Value(),
		}
	}
}
