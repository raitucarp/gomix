package styles

import (
	"github.com/raitucarp/gomix/value"
)

func Indent[Step SpacingStep](step Step) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(textIndentProp): spacing(step),
		}
	}
}

func NegIndent[Step SpacingStep](step Step) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(textIndentProp): negativeSpacing(step),
		}
	}
}

func IndentPx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(textIndentProp): "1px",
		}
	}
}

func NegIndentPx() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(textIndentProp): "-1px",
		}
	}
}

func IndentBy(val value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(textIndentProp): val.Value(),
		}
	}
}
