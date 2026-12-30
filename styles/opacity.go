package styles

import (
	"github.com/raitucarp/gomix/value"
)

func opacityValue(val value.Value) string {
	return val.Value()
}

func Opacity(val value.Value) ApplyProp {
	return func(s *Style) StyleProp {

		return &Properties{
			string(opacityProp): opacityValue(val),
		}
	}
}
