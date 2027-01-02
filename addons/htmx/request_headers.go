package htmx

import "net/http"

// The request headers htmx names the elements of a request in.
const (
	sourceHeader = "HX-Source"
	targetHeader = "HX-Target"
)

// SourceID is the id of the element that sent request, which htmx names
// with its tag in HX-Source, such as "button#save"; "" when it has none,
// or htmx did not send the request.
func SourceID(request *http.Request) string {
	return elementID(request.Header.Get(sourceHeader))
}

// TargetID is the id of the element the response of request goes into,
// which htmx names with its tag in HX-Target, such as "div#results"; ""
// when it has none, or htmx did not send the request.
func TargetID(request *http.Request) string {
	return elementID(request.Header.Get(targetHeader))
}
