package gomix

import (
	"log"
	"net/http"
	"net/http/httptest"
	"runtime"
	"slices"
	"sync"
)

// staticRequest is an address a static build requests from the app, and
// how it asks: a fragment answers only a request from htmx.
type staticRequest struct {
	address  string
	fragment bool
}

// writeStatic requests every address from router and writes each answer
// into the static site, as many at once as the machine runs goroutines in
// parallel. Each request renders from its own copy of its page, as the
// requests a server answers at once do, and an address is written from
// what it answers alone, so the order they finish in changes nothing
// written. An address listed twice is requested once.
func (app *Application) writeStatic(router http.Handler, requests []staticRequest) {
	requests = uniqueRequests(requests)
	pending := make(chan staticRequest)
	var workers sync.WaitGroup
	for range min(runtime.GOMAXPROCS(0), max(len(requests), 1)) {
		workers.Go(func() {
			for request := range pending {
				app.writeStaticRequest(router, request)
			}
		})
	}
	for _, request := range requests {
		pending <- request
	}
	close(pending)
	workers.Wait()
}

// writeStaticRequest requests one address from router and writes what it
// answers, or logs why it cannot.
func (app *Application) writeStaticRequest(router http.Handler, request staticRequest) {
	sent := httptest.NewRequest(http.MethodGet, request.address, nil)
	if request.fragment {
		sent.Header.Set("HX-Request", "true")
	}
	response := httptest.NewRecorder()
	router.ServeHTTP(response, sent)
	if status := response.Result().StatusCode; status != http.StatusOK {
		if request.fragment {
			log.Printf("Failed to generate fragment: %s, Status Code: %d\n", request.address, status)
		} else {
			log.Printf("Failed to generate path: %s, Status Code: %d\n", request.address, status)
		}
		return
	}
	app.writeGenerated(request.address, response.Body.Bytes())
}

// uniqueRequests is requests with each address once, in the order they
// are first listed.
func uniqueRequests(requests []staticRequest) []staticRequest {
	seen := make(map[string]bool, len(requests))
	return slices.DeleteFunc(slices.Clone(requests), func(request staticRequest) bool {
		if seen[request.address] {
			return true
		}
		seen[request.address] = true
		return false
	})
}
