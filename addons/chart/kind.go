package chart

// kind is the shape a chart is drawn in.
type kind string

// The shapes of chart.
const (
	kindLine      kind = "line"
	kindArea      kind = "area"
	kindBar       kind = "bar"
	kindPie       kind = "pie"
	kindDoughnut  kind = "doughnut"
	kindRadar     kind = "radar"
	kindPolarArea kind = "polarArea"
	kindScatter   kind = "scatter"
)
