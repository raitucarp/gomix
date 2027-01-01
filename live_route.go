package gomix

import "net/http"

// liveRoute is a route that holds its connection open, a web socket or an
// event stream: its path, and what answers it.
type liveRoute struct {
	path    LocationPath
	handler http.Handler
}
