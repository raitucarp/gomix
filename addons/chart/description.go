package chart

// description is what the browser draws a chart from, written into the
// page as JSON: data, not code.
type description struct {
	Kind       kind                 `json:"kind"`
	Labels     []string             `json:"labels,omitempty"`
	Series     []*seriesDescription `json:"series"`
	Title      string               `json:"title,omitempty"`
	Stacked    bool                 `json:"stacked,omitempty"`
	Horizontal bool                 `json:"horizontal,omitempty"`
	Smooth     bool                 `json:"smooth,omitempty"`
	Legend     LegendPosition       `json:"legend,omitempty"`
	Prefix     string               `json:"prefix,omitempty"`
	Suffix     string               `json:"suffix,omitempty"`
	Minimum    *float64             `json:"minimum,omitempty"`
	Maximum    *float64             `json:"maximum,omitempty"`
}

// seriesDescription is one series of a description.
type seriesDescription struct {
	Name   string    `json:"name"`
	Values []float64 `json:"values,omitempty"`
	Points []Point   `json:"points,omitempty"`
	Hue    Hue       `json:"hue,omitempty"`
	Dashed bool      `json:"dashed,omitempty"`
}
