package chart

import (
	"encoding/json"
	"strconv"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// ChartComponent is a chart: a figure that holds the canvas Chart.js
// draws on, the description it draws from and a table of the same data.
type ChartComponent struct {
	description description
	label       string
	height      int
}

func newChart(shape kind, parts []Part) *ChartComponent {
	chart := &ChartComponent{description: description{Kind: shape}, height: 320}
	for _, part := range parts {
		part.addTo(&chart.description)
	}
	return chart
}

// Line draws each series as a line through its values.
func Line(parts ...Part) *ChartComponent { return newChart(kindLine, parts) }

// Area draws each series as a line with the area under it filled; stacked,
// the areas rest on one another.
func Area(parts ...Part) *ChartComponent { return newChart(kindArea, parts) }

// Bar draws each series as a set of bars, one for each label.
func Bar(parts ...Part) *ChartComponent { return newChart(kindBar, parts) }

// Pie draws the first series as the slices of a pie, one for each label.
func Pie(parts ...Part) *ChartComponent { return newChart(kindPie, parts) }

// Doughnut is a pie with a hole in the middle.
func Doughnut(parts ...Part) *ChartComponent { return newChart(kindDoughnut, parts) }

// Radar draws each series as a shape on axes that start from the centre,
// one axis for each label.
func Radar(parts ...Part) *ChartComponent { return newChart(kindRadar, parts) }

// PolarArea draws the first series as slices of equal angle whose length
// is the value.
func PolarArea(parts ...Part) *ChartComponent { return newChart(kindPolarArea, parts) }

// Scatter plots series of points, made with Points and At.
func Scatter(parts ...Part) *ChartComponent { return newChart(kindScatter, parts) }

// Title writes a title above the chart.
func (chart *ChartComponent) Title(title string) *ChartComponent {
	chart.description.Title = title
	return chart
}

// Stacked stacks the series of a bar, line or area chart on one another.
func (chart *ChartComponent) Stacked() *ChartComponent {
	chart.description.Stacked = true
	return chart
}

// Horizontal lays a bar chart's bars along, not up.
func (chart *ChartComponent) Horizontal() *ChartComponent {
	chart.description.Horizontal = true
	return chart
}

// Smooth curves a line or area chart's lines between points.
func (chart *ChartComponent) Smooth() *ChartComponent {
	chart.description.Smooth = true
	return chart
}

// Legend places the legend, or hides it with LegendHidden.
func (chart *ChartComponent) Legend(position LegendPosition) *ChartComponent {
	chart.description.Legend = position
	return chart
}

// Prefix writes text before every value on the axes and in tooltips,
// such as "$".
func (chart *ChartComponent) Prefix(text string) *ChartComponent {
	chart.description.Prefix = text
	return chart
}

// Suffix writes text after every value on the axes and in tooltips, such
// as " ms" or "%".
func (chart *ChartComponent) Suffix(text string) *ChartComponent {
	chart.description.Suffix = text
	return chart
}

// Range fixes the value axis between minimum and maximum, in place of
// fitting it to the data.
func (chart *ChartComponent) Range(minimum, maximum float64) *ChartComponent {
	chart.description.Minimum, chart.description.Maximum = &minimum, &maximum
	return chart
}

// Height sets the chart's height in CSS pixels; 320 unless set. The chart
// is as wide as its container.
func (chart *ChartComponent) Height(pixels int) *ChartComponent {
	chart.height = pixels
	return chart
}

// Label describes the chart for screen readers, such as "Orders rose
// through the week"; the title, when there is one, unless set.
func (chart *ChartComponent) Label(text string) *ChartComponent {
	chart.label = text
	return chart
}

// Element builds the chart's figure.
func (chart *ChartComponent) Element() *element.HtmlElement {
	data, err := json.Marshal(chart.description)
	if err != nil {
		panic("gomix chart: " + err.Error())
	}
	label := chart.label
	if label == "" {
		label = chart.description.Title
	}
	canvas := element.Canvas(label).Element()
	canvas.AddAttribute("role", "img")
	if label != "" {
		canvas.Aria("label", label)
	}
	source := element.Script().Type("application/json").Content(string(data)).Element()
	source.AddAttributeBool(descriptionAttribute)
	figure := element.Figure(canvas, source, dataTable(chart.description)).Element()
	figure.AddAttributeBool(chartAttribute)
	figure.AddAttribute("style", heightProperty+":"+strconv.Itoa(chart.height)+"px")
	return figure
}

// Component returns the chart as a component, to style it.
func (chart *ChartComponent) Component() *components.Comp {
	return &components.Comp{El: chart.Element()}
}
