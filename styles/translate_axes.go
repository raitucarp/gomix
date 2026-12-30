package styles

import (
	"github.com/raitucarp/gomix/value"
)

// TranslateXY moves an element by x horizontally and y vertically in one
// utility, as in TranslateXY(Percent(50), Percent(-50)).
func TranslateXY(x value.Value, y value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(translateXProp):        x.Value(),
			string(translateYProp):        y.Value(),
			string(translatePropertyProp): translateXY,
		}
	}
}
