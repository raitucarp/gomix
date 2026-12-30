package chart

// SeriesPart is one series of values a chart draws: a line, a set of bars,
// the slices of a pie, or the points of a scatter plot.
type SeriesPart struct {
	series *seriesDescription
}

// Series is a named series of values, one for each label, in order.
func Series(name string, values ...float64) *SeriesPart {
	return &SeriesPart{series: &seriesDescription{Name: name, Values: values}}
}

// Points is a named series of points for a scatter plot, each made with
// At.
func Points(name string, points ...Point) *SeriesPart {
	return &SeriesPart{series: &seriesDescription{Name: name, Points: points}}
}

// Hue draws the series in a colour of the theme's palette.
func (series *SeriesPart) Hue(hue Hue) *SeriesPart {
	series.series.Hue = hue
	return series
}

// Dashed draws a line series with a dashed line.
func (series *SeriesPart) Dashed() *SeriesPart {
	series.series.Dashed = true
	return series
}

func (series *SeriesPart) addTo(description *description) {
	description.Series = append(description.Series, series.series)
}

// Point is a point of a scatter plot.
type Point struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// At is the point x across and y up.
func At(x, y float64) Point { return Point{X: x, Y: y} }
