package styles

import (
	"fmt"
	"strings"

	"github.com/raitucarp/gomix/value"
)

func RotateNone() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(rotateProp): "none",
		}
	}
}

// Rotate turns an element by an angle in degrees, like Tailwind's rotate-*;
// a negative angle turns it the other way. A value.Value is used as given.
func Rotate(val any) ApplyProp {
	return func(s *Style) StyleProp {
		var propValue string

		switch v := val.(type) {
		case int:
			propValue = degrees(fmt.Sprintf("%d", v))
		case float32:
			propValue = degrees(fmt.Sprintf("%v", v))
		case float64:
			propValue = degrees(fmt.Sprintf("%v", v))
		case value.Value:
			propValue = v.Value()
		}

		return &Properties{
			string(rotateProp): propValue,
		}
	}
}

// degrees writes an angle as Tailwind does: 45 is 45deg, and -45 is
// calc(45deg * -1).
func degrees(angle string) string {
	if magnitude, negative := strings.CutPrefix(angle, "-"); negative {
		return "calc(" + magnitude + "deg * -1)"
	}
	return angle + "deg"
}
