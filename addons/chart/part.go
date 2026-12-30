package chart

// Part is something a chart is made of: its labels or one of its series.
type Part interface {
	addTo(description *description)
}

// labelsPart names the points of a chart's series along its axis, or the
// slices of a pie.
type labelsPart []string

func (labels labelsPart) addTo(description *description) {
	description.Labels = append(description.Labels, labels...)
}

// Labels names the points along the chart's axis, in order: days, months,
// categories. A pie or doughnut names its slices.
func Labels(names ...string) Part { return labelsPart(names) }
