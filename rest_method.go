package gomix

// Method is what a request asks of the resource at its address, such as
// MethodGet to read it or MethodPost to add to it.
type Method string

// The methods of HTTP.
const (
	MethodGet     Method = "GET"
	MethodHead    Method = "HEAD"
	MethodPost    Method = "POST"
	MethodPut     Method = "PUT"
	MethodPatch   Method = "PATCH"
	MethodDelete  Method = "DELETE"
	MethodOptions Method = "OPTIONS"
	MethodConnect Method = "CONNECT"
	MethodTrace   Method = "TRACE"
)

// MethodAny routes every method to one handler, as pages and fragments
// are routed: a page answers the form posted to it.
const MethodAny Method = ""
