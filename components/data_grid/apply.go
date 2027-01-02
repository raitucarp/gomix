package data_grid

import "slices"

// Apply filters, sorts and pages rows held in memory as state asks,
// returning the page's rows and how many rows pass the filters. Data in a
// database is better queried there, from the same state.
func (grid *Grid[Row]) Apply(rows []Row, state State) (page []Row, total int) {
	var kept []Row
	for _, row := range rows {
		if grid.passes(row, state) {
			kept = append(kept, row)
		}
	}
	if column := grid.column(state.SortColumn); column != nil && column.sortable {
		slices.SortStableFunc(kept, func(first Row, second Row) int {
			if state.Direction == Descending {
				return column.compare(second, first)
			}
			return column.compare(first, second)
		})
	}
	total = len(kept)
	start := min(state.Offset(), total)
	end := min(start+max(state.PageSize, 1), total)
	return kept[start:end], total
}

// passes reports whether row passes every filter of state.
func (grid *Grid[Row]) passes(row Row, state State) bool {
	for key, filter := range state.Filters {
		if column := grid.column(key); column != nil && column.filterable && !column.matches(row, filter) {
			return false
		}
	}
	return true
}
