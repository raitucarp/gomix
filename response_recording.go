package gomix

import (
	"bufio"
	"net"
	"net/http"
)

// recordedResponse notes the status and the bytes of the response it
// wraps, for the log and for telemetry. It passes flushing and hijacking
// through, and Unwrap gives http.ResponseController what it wraps.
type recordedResponse struct {
	http.ResponseWriter
	status   int
	written  int64
	hijacked bool
}

func (response *recordedResponse) WriteHeader(status int) {
	if response.status == 0 && status >= 200 {
		response.status = status
	}
	response.ResponseWriter.WriteHeader(status)
}

func (response *recordedResponse) Write(data []byte) (int, error) {
	if response.status == 0 {
		response.status = http.StatusOK
	}
	written, err := response.ResponseWriter.Write(data)
	response.written += int64(written)
	return written, err
}

// Flush sends what is written so far.
func (response *recordedResponse) Flush() {
	if response.status == 0 {
		response.status = http.StatusOK
	}
	http.NewResponseController(response.ResponseWriter).Flush()
}

// Hijack hands the connection over, as a web socket asks.
func (response *recordedResponse) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	connection, readWriter, err := http.NewResponseController(response.ResponseWriter).Hijack()
	if err == nil {
		response.hijacked = true
		response.status = http.StatusSwitchingProtocols
	}
	return connection, readWriter, err
}

// Unwrap is the response the recording wraps.
func (response *recordedResponse) Unwrap() http.ResponseWriter {
	return response.ResponseWriter
}

// finalStatus is the status the response went out with: StatusOK for one
// whose handler wrote nothing.
func (response *recordedResponse) finalStatus() int {
	if response.status == 0 {
		return http.StatusOK
	}
	return response.status
}
