package slider

import "strconv"

// mark is a labelled point on the track.
type mark struct {
	value float64
	label string
}

// formatNumber renders a value as the inputs and the value text show it.
func formatNumber(value float64) string {
	return strconv.FormatFloat(value, 'f', -1, 64)
}

// marker renders a mark at its place along the track: a dot, and the label
// when there is one.
func (slider *RootComponent) marker(point mark) *HtmlElement {
	element := Span().Element()
	recipe.Part(element, partMarker)
	element.AddAttribute("data-value", formatNumber(point.value))
	at := Percent(slider.percent(point.value))
	if slider.orientation == OrientationVertical {
		element.Style(BottomBy(at))
	} else {
		element.Style(StartBy(at))
	}
	if point.label != "" {
		label := Span(Text(point.label)).Element()
		recipe.Part(label, partMarkerLabel)
		element.Children(label)
	}
	return element
}

// percent places a value along the track, from 0 to 100.
func (slider *RootComponent) percent(value float64) float64 {
	span := slider.options.Maximum - slider.options.Minimum
	if span <= 0 {
		return 0
	}
	return (value - slider.options.Minimum) / span * 100
}
