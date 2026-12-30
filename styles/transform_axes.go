package styles

import (
	"fmt"
	"strings"

	"github.com/raitucarp/gomix/value"
)

// Rotate, skew, scale and border spacing utilities keep each axis in its
// own custom property and set the property from all of them, as in
// Tailwind CSS, so axes set apart combine, also across variants. An axis
// that was never set does nothing.
var (
	transformFunctions = fmt.Sprintf("var(%s,) var(%s,) var(%s,) var(%s,) var(%s,)",
		rotateXProp, rotateYProp, rotateZProp, skewXProp, skewYProp)

	scaleXY  = fmt.Sprintf("var(%s, 1) var(%s, 1)", scaleXProp, scaleYProp)
	scaleXYZ = fmt.Sprintf("%s var(%s, 1)", scaleXY, scaleZProp)

	borderSpacingXY = fmt.Sprintf("var(%s, 0) var(%s, 0)", borderSpacingXProp, borderSpacingYProp)
)

// setAxes sets each axis to its value and property to composed.
func setAxes(property Prop, composed string, axes map[Prop]string) ApplyProp {
	return func(s *Style) StyleProp {
		properties := Properties{string(property): composed}
		for axis, axisValue := range axes {
			properties[string(axis)] = axisValue
		}
		return &properties
	}
}

// numberOrValue writes val with format if it is a Go number (negative
// numbers with negativeFormat and their magnitude), and as is if it is a
// CSS value.
func numberOrValue(val any, format string, negativeFormat string) string {
	if number, isNumber := stepOf(val); isNumber {
		if magnitude, negative := strings.CutPrefix(number, "-"); negative {
			return fmt.Sprintf(negativeFormat, magnitude)
		}
		return fmt.Sprintf(format, number)
	}
	if v, isValue := val.(value.Value); isValue {
		return v.Value()
	}
	return ""
}

// degreesOf writes an angle: 45 is 45deg and -45 is calc(45deg * -1), as
// in Tailwind CSS.
func degreesOf(val any) string {
	return numberOrValue(val, "%sdeg", "calc(%sdeg * -1)")
}

// percentageOf writes a scale factor: 50 is 50% and -50 is
// calc(50% * -1), as in Tailwind CSS.
func percentageOf(val any) string {
	return numberOrValue(val, "%s%%", "calc(%s%% * -1)")
}

// spacingOf writes a distance: a number is a step of the spacing scale.
func spacingOf(val any) string {
	return numberOrValue(val, "calc(var(--spacing) * %s)", "calc(var(--spacing) * -%s)")
}
