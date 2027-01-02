package data_grid

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/raitucarp/gomix/i18n"
)

// defaultPageSize is how many rows a page holds unless PageSize says.
const defaultPageSize = 10

// largestPageSize bounds the page size a request can ask for.
const largestPageSize = 500

// Grid is a data grid of Row values: its columns and where it is served.
// Declare it once and render it for each request.
type Grid[Row any] struct {
	name        string
	address     string
	caption     string
	translation *i18n.Phrase
	pageSize    int
	columns     []*Column[Row]
}

// New declares a grid called name, which is its element's id and the
// prefix of its query parameters, with columns in the order shown.
func New[Row any](name string, columns ...*Column[Row]) *Grid[Row] {
	return &Grid[Row]{name: name, pageSize: defaultPageSize, columns: columns}
}

// Address sets the address the grid is served at, which its links and
// filter form go to; the current page's address by default.
func (grid *Grid[Row]) Address(address string) *Grid[Row] {
	grid.address = address
	return grid
}

// Caption names the grid's table.
func (grid *Grid[Row]) Caption(text string) *Grid[Row] {
	grid.caption = text
	return grid
}

// CaptionTranslation names the grid's table with a phrase, said in the
// page's language.
func (grid *Grid[Row]) CaptionTranslation(phrase i18n.Phrase) *Grid[Row] {
	grid.translation = &phrase
	return grid
}

// PageSize sets how many rows a page holds unless a request asks for
// another number; ten by default.
func (grid *Grid[Row]) PageSize(size int) *Grid[Row] {
	grid.pageSize = max(1, size)
	return grid
}

// Name returns the grid's name.
func (grid *Grid[Row]) Name() string { return grid.name }

// State reads what request asks the grid for. A sort by a column that
// cannot be sorted, a filter of a column that cannot be filtered and a
// page out of range are dropped, so the state is always one the grid can
// show.
func (grid *Grid[Row]) State(request *http.Request) State {
	query := request.URL.Query()
	state := State{Direction: Ascending, Filters: map[string]string{}, Page: 1, PageSize: grid.pageSize}
	if column := grid.column(query.Get(parameter(grid.name, sortParameter))); column != nil && column.sortable {
		state.SortColumn = column.key
		state.Direction = parseDirection(query.Get(parameter(grid.name, directionParameter)))
	}
	for _, column := range grid.columns {
		if filter := strings.TrimSpace(query.Get(filterParameter(grid.name, column.key))); column.filterable && filter != "" {
			state.Filters[column.key] = filter
		}
	}
	if page, err := strconv.Atoi(query.Get(parameter(grid.name, pageParameter))); err == nil && page > 0 {
		state.Page = page
	}
	if size, err := strconv.Atoi(query.Get(parameter(grid.name, sizeParameter))); err == nil && size > 0 {
		state.PageSize = min(size, largestPageSize)
	}
	return state
}

// Refreshing reports whether request is the grid asking for itself, as it
// does through htmx when it sorts, filters or pages, so a route can answer
// with the grid alone instead of the whole page.
func (grid *Grid[Row]) Refreshing(request *http.Request) bool {
	return request.Header.Get(requestHeader) == "true" && request.Header.Get(targetHeader) == grid.name
}

// The headers htmx sends with a request: that it made it, and the id of
// the element it will swap.
const (
	requestHeader = "HX-Request"
	targetHeader  = "HX-Target"
)

// column is the column with key, or nil.
func (grid *Grid[Row]) column(key string) *Column[Row] {
	for _, column := range grid.columns {
		if column.key == key {
			return column
		}
	}
	return nil
}

// addressOf is the address of the grid in state.
func (grid *Grid[Row]) addressOf(state State) string {
	return grid.address + "?" + state.query(grid.name).Encode()
}
