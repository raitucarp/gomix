package gomix

import (
	"bufio"
	"errors"
	"log"
	"net"
	"net/http"
	"strings"
)

// compressedResponse compresses what a handler writes, once it knows
// enough to decide: the handler's headers say what the body is, and the
// first bytes say whether it is worth compressing. Until then it holds
// the status and the bytes back.
type compressedResponse struct {
	http.ResponseWriter
	encoding ContentEncoding
	minimum  int

	status   int
	held     []byte
	decided  bool
	encoder  compressor
	hijacked bool
}

// WriteHeader holds the status until the body decides how it is sent.
func (response *compressedResponse) WriteHeader(status int) {
	if status >= 100 && status < 200 {
		response.ResponseWriter.WriteHeader(status)
		return
	}
	if response.decided || response.status != 0 {
		return
	}
	response.status = status
	if !bodyAllowed(status) {
		response.decide(false)
	}
}

// Write holds the first bytes, then compresses or passes them on.
func (response *compressedResponse) Write(data []byte) (int, error) {
	if response.status == 0 {
		response.status = http.StatusOK
	}
	if !response.decided {
		response.held = append(response.held, data...)
		if len(response.held) < response.minimum {
			return len(data), nil
		}
		held := response.held
		response.held = nil
		response.decide(true)
		if _, err := response.body().Write(held); err != nil {
			return 0, err
		}
		return len(data), nil
	}
	return response.body().Write(data)
}

// body is where the body goes: through the encoder, or straight on.
func (response *compressedResponse) body() interface{ Write([]byte) (int, error) } {
	if response.encoder != nil {
		return response.encoder
	}
	return response.ResponseWriter
}

// decide sends the header, compressing the body when long says it is
// long enough and the headers say it is worth it.
func (response *compressedResponse) decide(long bool) {
	response.decided = true
	header := response.Header()
	if header.Get(string(HeaderContentType)) == "" && len(response.held) > 0 {
		header.Set(string(HeaderContentType), http.DetectContentType(response.held))
	}
	if long && bodyAllowed(response.status) && header.Get(string(HeaderContentEncoding)) == "" &&
		compressible(header.Get(string(HeaderContentType))) {
		header.Set(string(HeaderContentEncoding), string(response.encoding))
		header.Del(string(HeaderContentLength))
		if tag := header.Get(string(HeaderETag)); tag != "" && !strings.HasPrefix(tag, "W/") {
			// The compressed body differs from the one the tag names.
			header.Set(string(HeaderETag), "W/"+tag)
		}
		response.encoder = borrowCompressor(response.encoding, response.ResponseWriter)
	}
	if compressible(header.Get(string(HeaderContentType))) {
		addVary(header, HeaderAcceptEncoding)
	}
	if response.status == 0 {
		response.status = http.StatusOK
	}
	response.ResponseWriter.WriteHeader(response.status)
}

// Flush sends what is written so far: a handler that flushes, such as a
// long page streamed in parts, decides with what it has.
func (response *compressedResponse) Flush() {
	if !response.decided {
		held := response.held
		response.held = nil
		response.decide(len(held) >= response.minimum)
		response.body().Write(held)
	}
	if response.encoder != nil {
		response.encoder.Flush()
	}
	http.NewResponseController(response.ResponseWriter).Flush()
}

// Hijack hands the connection over, as a web socket asks, uncompressed.
func (response *compressedResponse) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	if response.decided {
		return nil, nil, errors.New("gomix: the response has started")
	}
	response.decided = true
	response.hijacked = true
	return http.NewResponseController(response.ResponseWriter).Hijack()
}

// Unwrap is the response compression wraps, for http.ResponseController.
func (response *compressedResponse) Unwrap() http.ResponseWriter {
	return response.ResponseWriter
}

// finish sends what is held, too short to compress, and ends the
// compressed body.
func (response *compressedResponse) finish() {
	if response.hijacked {
		return
	}
	if !response.decided {
		held := response.held
		response.held = nil
		if response.status == 0 && len(held) == 0 {
			return
		}
		response.decide(false)
		response.ResponseWriter.Write(held)
	}
	if response.encoder != nil {
		if err := response.encoder.Close(); err != nil {
			log.Printf("gomix: compress a response: %v", err)
		}
		returnCompressor(response.encoding, response.encoder)
		response.encoder = nil
	}
}

// bodyAllowed is whether a response of status may have a body.
func bodyAllowed(status int) bool {
	return status != http.StatusNoContent && status != http.StatusNotModified && status >= 200
}

// addVary adds name to the response's Vary header, once.
func addVary(header http.Header, name HeaderName) {
	for _, value := range header.Values(string(HeaderVary)) {
		for field := range strings.SplitSeq(value, ",") {
			if strings.EqualFold(strings.TrimSpace(field), string(name)) {
				return
			}
		}
	}
	header.Add(string(HeaderVary), string(name))
}
