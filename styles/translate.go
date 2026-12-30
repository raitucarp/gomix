package styles

import (
	"fmt"

	"github.com/raitucarp/gomix/value"
)

// Translate utilities keep each axis in its own custom property and set
// translate from all of them, as in Tailwind CSS, so TranslateX and
// TranslateY can be combined, also across variants: TranslateX(4),
// Hover(TranslateY(-1)). An axis that was never set is 0.
var (
	translateXY = fmt.Sprintf("var(%s, 0) var(%s, 0)", translateXProp, translateYProp)

	translateXYZ = fmt.Sprintf("%s var(%s, 0)", translateXY, translateZProp)
)

// translateDistance renders a distance: a number is a step of the spacing
// scale, a ratio is a share of the element's size (Fraction(Number(1),
// Number(2)) is 50%) and any other value is written as is.
func translateDistance(val any, negative bool) string {
	if step, isNumber := stepOf(val); isNumber {
		if negative {
			return "calc(var(--spacing) * -" + step + ")"
		}
		return "calc(var(--spacing) * " + step + ")"
	}
	switch v := val.(type) {
	case *value.RatioValue:
		if negative {
			return fmt.Sprintf("calc(%s * -100%%)", v.Value())
		}
		return fmt.Sprintf("calc(%s * 100%%)", v.Value())
	case value.Value:
		if negative {
			return fmt.Sprintf("calc(%s * -1)", v.Value())
		}
		return v.Value()
	}
	return ""
}

// translateAxes sets the given axes to distance and translate from them.
func translateAxes(distance string, axes ...Prop) ApplyProp {
	translate := translateXY
	for _, axis := range axes {
		if axis == translateZProp {
			translate = translateXYZ
		}
	}
	return func(s *Style) StyleProp {
		properties := Properties{string(translatePropertyProp): translate}
		for _, axis := range axes {
			properties[string(axis)] = distance
		}
		return &properties
	}
}

func TranslateNone() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(translatePropertyProp): "none",
		}
	}
}

func Translate(val any) ApplyProp {
	return translateAxes(translateDistance(val, false), translateXProp, translateYProp)
}

func NegTranslate(val any) ApplyProp {
	return translateAxes(translateDistance(val, true), translateXProp, translateYProp)
}

func TranslateFull() ApplyProp {
	return translateAxes("100%", translateXProp, translateYProp)
}

func NegTranslateFull() ApplyProp {
	return translateAxes("-100%", translateXProp, translateYProp)
}

func TranslatePx() ApplyProp {
	return translateAxes("1px", translateXProp, translateYProp)
}

func NegTranslatePx() ApplyProp {
	return translateAxes("-1px", translateXProp, translateYProp)
}

func TranslateX(val any) ApplyProp {
	return translateAxes(translateDistance(val, false), translateXProp)
}

func NegTranslateX(val any) ApplyProp {
	return translateAxes(translateDistance(val, true), translateXProp)
}

func TranslateXFull() ApplyProp {
	return translateAxes("100%", translateXProp)
}

func NegTranslateXFull() ApplyProp {
	return translateAxes("-100%", translateXProp)
}

func TranslateXPx() ApplyProp {
	return translateAxes("1px", translateXProp)
}

func NegTranslateXPx() ApplyProp {
	return translateAxes("-1px", translateXProp)
}

func TranslateY(val any) ApplyProp {
	return translateAxes(translateDistance(val, false), translateYProp)
}

func NegTranslateY(val any) ApplyProp {
	return translateAxes(translateDistance(val, true), translateYProp)
}

func TranslateYFull() ApplyProp {
	return translateAxes("100%", translateYProp)
}

func NegTranslateYFull() ApplyProp {
	return translateAxes("-100%", translateYProp)
}

func TranslateYPx() ApplyProp {
	return translateAxes("1px", translateYProp)
}

func NegTranslateYPx() ApplyProp {
	return translateAxes("-1px", translateYProp)
}

func TranslateZ(val any) ApplyProp {
	return translateAxes(translateDistance(val, false), translateZProp)
}

func NegTranslateZ(val any) ApplyProp {
	return translateAxes(translateDistance(val, true), translateZProp)
}

func TranslateZPx() ApplyProp {
	return translateAxes("1px", translateZProp)
}

func NegTranslateZPx() ApplyProp {
	return translateAxes("-1px", translateZProp)
}
