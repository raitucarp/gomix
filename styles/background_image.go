package styles

import (
	"fmt"
	"strings"

	"github.com/raitucarp/gomix/value"
)

func Bg(val value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(backgroundImageProp): val.Value(),
		}
	}
}

func BgNone() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(backgroundImageProp): "none",
		}
	}
}

// gradientImage sets the background to a gradient of the colour stops From,
// Via and To set, interpolated in oklab, as in Tailwind CSS. The position is
// what comes before the stops, such as a direction or an angle, and may be
// empty.
func gradientImage(function string, position string) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(backgroundImageProp): fmt.Sprintf("%s(%s, %s)",
				function,
				strings.TrimSpace(position+" in oklab"),
				s.theme.UseVarKey(themeCustom, "gradient-stops"),
			),
		}
	}
}

// gradientWithFallback sets the background to a gradient of the colour
// stops, or to the gradient written by val when no stop is set, as in
// Tailwind CSS: BgLinear(Literal("red, blue")) is bg-linear-[red,blue].
func gradientWithFallback(function string, val value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(backgroundImageProp): fmt.Sprintf("%s(var(%s, %s))",
				function,
				s.theme.VarKey(themeCustom, "gradient-stops"),
				val.Value(),
			),
		}
	}
}

// gradientAngleOf writes val as the angle of a gradient: an angle as is,
// and a number as degrees, with -45 as calc(45deg * -1), as in Tailwind
// CSS. It reports false for any other value.
func gradientAngleOf(val value.Value) (angle string, isAngle bool) {
	switch val.(type) {
	case *value.Angle:
		return val.Value(), true
	case *value.NumberValue[int], *value.NumberValue[float32], *value.NumberValue[float64]:
		number := val.Value()
		if magnitude, negative := strings.CutPrefix(number, "-"); negative {
			return "calc(" + magnitude + "deg * -1)", true
		}
		return number + "deg", true
	}
	return "", false
}

func BgLinearToT() ApplyProp {
	return gradientImage("linear-gradient", "to top")
}

func BgLinearToTr() ApplyProp {
	return gradientImage("linear-gradient", "to top right")
}

func BgLinearToR() ApplyProp {
	return gradientImage("linear-gradient", "to right")
}

func BgLinearToBr() ApplyProp {
	return gradientImage("linear-gradient", "to bottom right")
}

func BgLinearToB() ApplyProp {
	return gradientImage("linear-gradient", "to bottom")
}

func BgLinearToBl() ApplyProp {
	return gradientImage("linear-gradient", "to bottom left")
}

func BgLinearToL() ApplyProp {
	return gradientImage("linear-gradient", "to left")
}

func BgLinearToTl() ApplyProp {
	return gradientImage("linear-gradient", "to top left")
}

// BgLinear sets a linear gradient at an angle: an angle, or a number of
// degrees, so BgLinear(Number(45)) is bg-linear-45. Any other value is the
// gradient used when no colour stop is set.
func BgLinear(val value.Value) ApplyProp {
	if angle, isAngle := gradientAngleOf(val); isAngle {
		return gradientImage("linear-gradient", angle)
	}
	return gradientWithFallback("linear-gradient", val)
}

// BgRadial sets a radial gradient of the colour stops. Given a value, it is
// the gradient used when no colour stop is set.
func BgRadial(val ...value.Value) ApplyProp {
	if len(val) == 0 {
		return gradientImage("radial-gradient", "")
	}
	return gradientWithFallback("radial-gradient", val[0])
}

// BgConic sets a conic gradient of the colour stops, starting at an angle
// when given one, or a number of degrees: BgConic(Number(180)) is
// bg-conic-180. Any other value is written as the background image.
func BgConic(val ...value.Value) ApplyProp {
	if len(val) == 0 {
		return gradientImage("conic-gradient", "")
	}
	if angle, isAngle := gradientAngleOf(val[0]); isAngle {
		return gradientImage("conic-gradient", "from "+angle)
	}
	return Bg(val[0])
}
