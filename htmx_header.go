package gomix

import "net/http"

// The headers htmx sends with its requests and reads from the responses,
// written the way Go's net/http keeps them.
const (
	// HeaderHtmxRequest is "true" on every request htmx sends.
	HeaderHtmxRequest HeaderName = "Hx-Request"
	// HeaderHtmxRedirect sends the browser to an address with a full
	// page load.
	HeaderHtmxRedirect HeaderName = "Hx-Redirect"
	// HeaderHtmxLocation has htmx fetch an address and swap it into the
	// page, as a boosted link does, without a full page load.
	HeaderHtmxLocation HeaderName = "Hx-Location"
)

// htmxRequestMark is the value of HeaderHtmxRequest on a request htmx
// sent.
const htmxRequestMark = "true"

// fromHtmx reports whether htmx sent the request.
func fromHtmx(request *http.Request) bool {
	return request != nil && request.Header.Get(string(HeaderHtmxRequest)) == htmxRequestMark
}
