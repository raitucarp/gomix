package chart

// LegendPosition is where a chart's legend sits, or whether it shows.
type LegendPosition string

// Where the legend sits. Charts with more than one series, and pies,
// doughnuts and polar areas, show it at the top unless told otherwise.
const (
	LegendTop    LegendPosition = "top"
	LegendBottom LegendPosition = "bottom"
	LegendStart  LegendPosition = "left"
	LegendEnd    LegendPosition = "right"
	LegendHidden LegendPosition = "hidden"
)
