package data_grid

// The names of a grid's query parameters, after the grid's own name, so
// two grids on one page keep their states apart: orders-sort=total.
const (
	sortParameter      = "sort"
	directionParameter = "direction"
	pageParameter      = "page"
	sizeParameter      = "size"
	filterPrefix       = "filter-"
)

// parameter is the query parameter of the grid called name.
func parameter(name string, suffix string) string { return name + "-" + suffix }

// filterParameter is the query parameter of a column's filter.
func filterParameter(name string, column string) string {
	return parameter(name, filterPrefix+column)
}
