package gomix

import (
	"context"
	"net/http"
)

// Request is what an API handler is asked: Address, the route's variables
// and query string read into their struct, and Body, what the client sent,
// read from JSON or a form and checked by its Validate method, if it has
// one. A request that sends no body has Nothing.
type Request[Address, Body any] struct {
	Address Address
	Body    Body

	request *http.Request
}

// Method is the request's method.
func (request Request[Address, Body]) Method() Method {
	return Method(request.request.Method)
}

// Header is the value of a header of the request, or "" when it has none.
func (request Request[Address, Body]) Header(name HeaderName) string {
	return request.request.Header.Get(string(name))
}

// Cookie is the value of the request's cookie called name, and whether it
// sent one.
func (request Request[Address, Body]) Cookie(name string) (string, bool) {
	cookie, err := request.request.Cookie(name)
	if err != nil {
		return "", false
	}
	return cookie.Value, true
}

// Context is the request's context, which ends when the client goes away.
func (request Request[Address, Body]) Context() context.Context {
	return request.request.Context()
}

// Request is the request as Go's net/http holds it, for what Request does
// not offer. Another route's Address reads from it too.
func (request Request[Address, Body]) Request() *http.Request {
	return request.request
}

// heldRequest gives a bare request to Route.Address.
type heldRequest struct {
	request *http.Request
}

func (held heldRequest) Request() *http.Request {
	return held.request
}
