package gomix

import (
	"bufio"
	"net"
	"net/http"
)

// hookedResponse is a response that runs its hooks once, just before its
// header goes out: the layers that wrap every request, such as sessions,
// use it to add a header, such as a cookie, at the last moment, after the
// handler has had its say. It passes flushing and hijacking through, and
// Unwrap gives http.ResponseController what it wraps, so web sockets and
// event streams work through it.
type hookedResponse struct {
	http.ResponseWriter
	hooks   []func()
	written bool
}

// hookResponse wraps writer so hook runs before its header goes out. A
// writer that is a hookedResponse already takes hook as one more.
func hookResponse(writer http.ResponseWriter, hook func()) http.ResponseWriter {
	if hooked, already := writer.(*hookedResponse); already && !hooked.written {
		hooked.hooks = append(hooked.hooks, hook)
		return hooked
	}
	return &hookedResponse{ResponseWriter: writer, hooks: []func(){hook}}
}

// beforeHeader runs the hooks, the first time only.
func (response *hookedResponse) beforeHeader() {
	if response.written {
		return
	}
	response.written = true
	for _, hook := range response.hooks {
		hook()
	}
}

func (response *hookedResponse) WriteHeader(status int) {
	if status >= 100 && status < 200 && status != http.StatusSwitchingProtocols {
		response.ResponseWriter.WriteHeader(status)
		return
	}
	response.beforeHeader()
	response.ResponseWriter.WriteHeader(status)
}

func (response *hookedResponse) Write(data []byte) (int, error) {
	response.beforeHeader()
	return response.ResponseWriter.Write(data)
}

// Flush sends what is written so far, as an event stream asks.
func (response *hookedResponse) Flush() {
	response.beforeHeader()
	http.NewResponseController(response.ResponseWriter).Flush()
}

// Hijack hands the connection over, as a web socket asks.
func (response *hookedResponse) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	response.beforeHeader()
	return http.NewResponseController(response.ResponseWriter).Hijack()
}

// Unwrap is the response the hooks wrap, for http.ResponseController.
func (response *hookedResponse) Unwrap() http.ResponseWriter {
	return response.ResponseWriter
}

// finish runs the hooks of a response whose handler wrote nothing, so
// what they add still goes out with the empty answer.
func (response *hookedResponse) finish() {
	response.beforeHeader()
}
