package chart

// The attributes and classes of a chart's elements.
const (
	// chartAttribute marks the figure that holds a chart.
	chartAttribute = "data-chart"
	// descriptionAttribute marks the JSON a chart is drawn from.
	descriptionAttribute = "data-chart-description"
	// heightProperty is the CSS property that sets a chart's height.
	heightProperty = "--gomix-chart-height"
	// dataClass is the class of the element that holds a chart's data
	// table; hiding it, not the table, hides the table, which ignores a
	// height smaller than its rows.
	dataClass = "gomix-chart__data"
)
