package htmx

import "time"

// requestConfiguration is the value of hx-request.
type requestConfiguration struct {
	Timeout     int64 `json:"timeout,omitempty"`
	Credentials bool  `json:"credentials,omitempty"`
	NoHeaders   bool  `json:"noHeaders,omitempty"`
}

// RequestTimeout aborts the request after timeout: hx-request.
func (builder *htmx) RequestTimeout(timeout time.Duration) *htmx {
	builder.request.Timeout = timeout.Milliseconds()
	return builder.json("hx-request", builder.request)
}

// RequestWithCredentials sends cookies and authorization headers with a
// request to another origin: hx-request.
func (builder *htmx) RequestWithCredentials() *htmx {
	builder.request.Credentials = true
	return builder.json("hx-request", builder.request)
}

// RequestWithoutHeaders sends the request without htmx's HX- headers:
// hx-request.
func (builder *htmx) RequestWithoutHeaders() *htmx {
	builder.request.NoHeaders = true
	return builder.json("hx-request", builder.request)
}
