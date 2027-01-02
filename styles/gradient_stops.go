package styles

import (
	"fmt"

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

// gradientColorStop is one of the colour stops: the properties holding its
// colour and position, and the stops its colour composes.
type gradientColorStop struct {
	color    Prop
	position Prop
	stops    map[Prop]string
}

var (
	fromColorStop = gradientColorStop{gradientFrom, gradientFromPosition, map[Prop]string{
		gradientStops: twoStops,
	}}
	viaColorStop = gradientColorStop{gradientVia, gradientViaPosition, map[Prop]string{
		gradientViaStops: threeStops,
		gradientStops:    middleStops,
	}}
	toColorStop = gradientColorStop{gradientTo, gradientToPosition, map[Prop]string{
		gradientStops: twoStops,
	}}
)

// From sets the colour a gradient starts with, or given a percentage,
// where that colour stops: From(Percent(10)) is from-10%.
func From(val value.Value) ApplyProp {
	return fromColorStop.set(val)
}

// Via sets a colour in the middle of a gradient, or given a percentage,
// where that colour is.
func Via(val value.Value) ApplyProp {
	return viaColorStop.set(val)
}

// To sets the colour a gradient ends with, or given a percentage, where
// that colour starts.
func To(val value.Value) ApplyProp {
	return toColorStop.set(val)
}

// set sets a percentage as the position of the stop, and any other value
// as its colour.
func (stop gradientColorStop) set(val value.Value) ApplyProp {
	if percentage, isPercentage := val.(*value.PercentageValue); isPercentage {
		position := percentage.Value()
		return func(s *Style) StyleProp {
			return &Properties{string(stop.position): position}
		}
	}
	return stop.setColor(val.Value())
}

// setColor sets the colour of the stop, together with the stops it
// composes.
func (stop gradientColorStop) setColor(color string) ApplyProp {
	return stop.setColorOf(func(*Style) string { return color })
}

// setThemeColor sets the colour of the stop to a colour of the theme, such
// as sky-500.
func (stop gradientColorStop) setThemeColor(key string) ApplyProp {
	return stop.setColorOf(func(s *Style) string { return s.theme.UseVarKey(themeColor, key) })
}

// setColorOf sets the colour of the stop to what color writes with the
// style's theme, together with the stops it composes.
func (stop gradientColorStop) setColorOf(color func(s *Style) string) ApplyProp {
	return func(s *Style) StyleProp {
		properties := Properties{string(stop.color): color(s)}
		for property, stops := range stop.stops {
			properties[string(property)] = stops
		}
		return &properties
	}
}
