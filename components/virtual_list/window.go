package virtual_list

import (
	"net/http"
	"strconv"
)

// The query parameters the script adds to the address.
const (
	parameterOffset = "offset"
	parameterLimit  = "limit"
)

// largestLimit is the most rows a window may ask for, so a request cannot
// make the server render without end.
const largestLimit = 500

// Window is the part of the list the script asks for.
type Window struct {
	// Offset is the index of the first row, counting from zero.
	Offset int
	// Limit is how many rows it asks for.
	Limit int
}

// ReadWindow reads the window a request asks for. A missing or unreadable
// offset is zero, and a missing or unreadable limit is pageSize; the
// limit is at most 500.
func ReadWindow(request *http.Request, pageSize int) Window {
	query := request.URL.Query()
	window := Window{Limit: pageSize}
	if offset, err := strconv.Atoi(query.Get(parameterOffset)); err == nil && offset > 0 {
		window.Offset = offset
	}
	if limit, err := strconv.Atoi(query.Get(parameterLimit)); err == nil && limit > 0 {
		window.Limit = limit
	}
	window.Limit = min(window.Limit, largestLimit)
	return window
}
