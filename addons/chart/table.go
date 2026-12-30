package chart

import (
	"strconv"

	"github.com/raitucarp/gomix/element"
)

// dataTable lays a chart's data out as a table, inside the element that
// hides it once the chart is drawn: a row for each label, or
// each point, and a column for each series.
func dataTable(chart description) element.IsElement {
	header := []element.IsElement{element.Th().Scope(element.ScopeCol)}
	for _, series := range chart.Series {
		header = append(header, element.Th(element.Text(series.Name)).Scope(element.ScopeCol))
	}
	var rows []element.IsElement
	if chart.Kind == kindScatter {
		for _, series := range chart.Series {
			for _, point := range series.Points {
				rows = append(rows, element.Tr(
					element.Th(element.Text(series.Name)).Scope(element.ScopeRow),
					element.Td(element.Text(number(point.X)+", "+number(point.Y))),
				))
			}
		}
	} else {
		for index, label := range chart.Labels {
			cells := []element.IsElement{element.Th(element.Text(label)).Scope(element.ScopeRow)}
			for _, series := range chart.Series {
				value := ""
				if index < len(series.Values) {
					value = chart.Prefix + number(series.Values[index]) + chart.Suffix
				}
				cells = append(cells, element.Td(element.Text(value)))
			}
			rows = append(rows, element.Tr(cells...))
		}
	}
	holder := element.Div(element.Table(element.THead(element.Tr(header...)), element.TBody(rows...))).Element()
	holder.AddAttribute("class", dataClass)
	return holder
}

// number writes a value as briefly as it can be read back.
func number(value float64) string {
	return strconv.FormatFloat(value, 'f', -1, 64)
}
