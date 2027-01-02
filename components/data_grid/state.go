package data_grid

import (
	"maps"
	"net/url"
	"slices"
	"strconv"
)

// State is what a reader asked a grid for: the column the rows are sorted
// by and in which direction, the filters, and the page. A route reads it
// with Grid.State and loads the rows it asks for.
type State struct {
	// SortColumn is the key of the column the rows are sorted by, or empty
	// for the order the rows come in.
	SortColumn string
	// Direction is the order of the sort.
	Direction Direction
	// Filters holds each filtered column's filter, by column key.
	Filters map[string]string
	// Page is the page shown, counted from one.
	Page int
	// PageSize is how many rows a page holds.
	PageSize int
}

// keyed is a column of any grid.
type keyed interface{ Key() string }

// SortsBy reports whether the rows are sorted by column.
func (state State) SortsBy(column keyed) bool { return state.SortColumn == column.Key() }

// Filter returns the filter of column, or empty when it is not filtered.
func (state State) Filter(column keyed) string { return state.Filters[column.Key()] }

// Offset is how many rows come before the page, for a database query.
func (state State) Offset() int { return (max(state.Page, 1) - 1) * state.PageSize }

// withPage returns the state on another page.
func (state State) withPage(page int) State {
	state.Page = page
	return state
}

// withSort returns the state sorted by column in direction, back on the
// first page.
func (state State) withSort(column string, direction Direction) State {
	state.SortColumn, state.Direction, state.Page = column, direction, 1
	return state
}

// query writes the state as the query of an address, with the parameter
// names of the grid called name.
func (state State) query(name string) url.Values {
	values := url.Values{}
	if state.SortColumn != "" {
		values.Set(parameter(name, sortParameter), state.SortColumn)
		values.Set(parameter(name, directionParameter), string(state.Direction))
	}
	for _, key := range slices.Sorted(maps.Keys(state.Filters)) {
		if state.Filters[key] != "" {
			values.Set(filterParameter(name, key), state.Filters[key])
		}
	}
	if state.Page > 1 {
		values.Set(parameter(name, pageParameter), strconv.Itoa(state.Page))
	}
	values.Set(parameter(name, sizeParameter), strconv.Itoa(state.PageSize))
	return values
}
