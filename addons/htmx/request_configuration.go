package htmx

import "time"

// requestConfiguration is the value of hx-config: settings of the
// request htmx sends.
type requestConfiguration struct {
	Timeout     int64  `json:"timeout,omitempty"`
	Credentials string `json:"credentials,omitempty"`
}

// credentialsIncluded sends cookies and authorization headers to every
// origin, as fetch's credentials option has it.
const credentialsIncluded = "include"

// RequestTimeout aborts the request after timeout, where htmx waits a
// minute otherwise: hx-config.
func (builder *htmx) RequestTimeout(timeout time.Duration) *htmx {
	builder.request.Timeout = timeout.Milliseconds()
	return builder.json("hx-config", builder.request)
}

// RequestWithCredentials sends cookies and authorization headers with a
// request to another origin: hx-config.
func (builder *htmx) RequestWithCredentials() *htmx {
	builder.request.Credentials = credentialsIncluded
	return builder.json("hx-config", builder.request)
}
