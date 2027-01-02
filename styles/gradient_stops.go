package styles

import (
	"fmt"
	"maps"

	"github.com/raitucarp/gomix/value"
)

// The colour stops of the gradient utilities, as in Tailwind CSS. From, Via
// and To each set a colour, or with a percentage its position, and the
// stops are composed from all of them, so the three combine in any order
// and across variants. A colour not set is transparent, and a position not
// set is 0%, 50% or 100%. The properties are registered in the utility base
// so that they do not inherit: an element never takes its parent's stops.
var (
	fromStop = gradientStop(gradientFrom, gradientFromPosition, "0%")
	viaStop  = gradientStop(gradientVia, gradientViaPosition, "50%")
	toStop   = gradientStop(gradientTo, gradientToPosition, "100%")

	// threeStops are the stops with a middle colour, which Via sets.
	threeStops = fromStop + ", " + viaStop + ", " + toStop
	// twoStops are the stops From and To set: the three stops when Via
	// has set them on the element, else the two ends.
	twoStops = fmt.Sprintf("var(%s, %s, %s)", gradientViaStops, fromStop, toStop)
	// middleStops are the stops Via sets: the three stops.
	middleStops = fmt.Sprintf("var(%s)", gradientViaStops)
)

// transparentColor is the colour of a stop not set.
const transparentColor = "#0000"

// gradientStop reads a colour stop: its colour at its position, each with
// its default.
func gradientStop(color Prop, position Prop, defaultPosition string) string {
	return fmt.Sprintf("var(%s, %s) var(%s, %s)", color, transparentColor, position, defaultPosition)
}

// From sets the colour a gradient starts with, or given a percentage,
// where that colour stops: From(Percent(10)) is from-10%.
func From(val value.Value) ApplyProp {
	return setGradientStop(val, gradientFrom, gradientFromPosition, map[Prop]string{
		gradientStops: twoStops,
	})
}

// Via sets a colour in the middle of a gradient, or given a percentage,
// where that colour is.
func Via(val value.Value) ApplyProp {
	return setGradientStop(val, gradientVia, gradientViaPosition, map[Prop]string{
		gradientViaStops: threeStops,
		gradientStops:    middleStops,
	})
}

// To sets the colour a gradient ends with, or given a percentage, where
// that colour starts.
func To(val value.Value) ApplyProp {
	return setGradientStop(val, gradientTo, gradientToPosition, map[Prop]string{
		gradientStops: twoStops,
	})
}

// setGradientStop sets a percentage as the position of a stop, and any
// other value as its colour, together with the stops the colour composes.
func setGradientStop(val value.Value, color Prop, position Prop, stops map[Prop]string) ApplyProp {
	declarations := map[Prop]string{}
	if percentage, isPercentage := val.(*value.PercentageValue); isPercentage {
		declarations[position] = percentage.Value()
	} else {
		declarations[color] = val.Value()
		maps.Copy(declarations, stops)
	}
	return func(s *Style) StyleProp {
		properties := Properties{}
		for property, propertyValue := range declarations {
			properties[string(property)] = propertyValue
		}
		return &properties
	}
}
