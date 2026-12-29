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

func RotateX(val any) ApplyProp {
	return func(s *Style) StyleProp {
		var propValue string

		switch v := val.(type) {
		case int, float32, float64:
			propValue = fmt.Sprintf("rotateX(%vdeg) %s", v, s.theme.UseVarKey(themeCustom, "rotate-y"))

		case value.Value:
			propValue = fmt.Sprintf("rotateX(%s) %s", v.Value(), s.theme.UseVarKey(themeCustom, "rotate-y"))
		}

		return &Properties{
			string(transformProp): propValue,
		}
	}
}

func RotateY(val any) ApplyProp {
	return func(s *Style) StyleProp {
		var propValue string

		switch v := val.(type) {
		case int, float32, float64:
			propValue = fmt.Sprintf("%s rotateY(%vdeg)", s.theme.UseVarKey(themeCustom, "rotate-x"), v)

		case value.Value:
			propValue = fmt.Sprintf("%s rotateY(%s)", s.theme.UseVarKey(themeCustom, "rotate-x"), v.Value())

		}

		return &Properties{
			string(transformProp): propValue,
		}
	}
}

func RotateZ(val any) ApplyProp {
	return func(s *Style) StyleProp {
		var propValue string

		switch v := val.(type) {
		case int, float32, float64:
			propValue = fmt.Sprintf("%s %s rotateZ(%vdeg)",
				s.theme.UseVarKey(themeCustom, "rotate-x"),
				s.theme.UseVarKey(themeCustom, "rotate-y"),
				v)
		case value.Value:
			propValue = fmt.Sprintf("%s %s rotateZ(%s)",
				s.theme.UseVarKey(themeCustom, "rotate-x"),
				s.theme.UseVarKey(themeCustom, "rotate-y"),
				v.Value())

		}

		return &Properties{
			string(transformProp): propValue,
		}
	}
}
