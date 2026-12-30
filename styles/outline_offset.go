package styles

import (
	"github.com/raitucarp/gomix/value"
)

// OutlineOffset sets the space between an outline and the border edge. A
// plain number is taken as pixels (OutlineOffset(Number(2)) is
// outline-offset-2); without a value it is 1px.
func OutlineOffset(val ...value.Value) ApplyProp {
	propValue := "1px"
	if len(val) > 0 {
		propValue = pixelsOf(val[0])
	}
	return func(s *Style) StyleProp {
		return &Properties{
			string(outlineOffsetProp): propValue,
		}
	}
}
