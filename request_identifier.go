package gomix

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"
)

// HeaderRequestID carries a request's identifier: the one a proxy in front
// gave it, or one RequestLog makes, sent back with the response so a
// visitor's report can be found in the log.
const HeaderRequestID HeaderName = "X-Request-Id"

// requestIDKey keeps a request's identifier in its context.
type requestIDKey struct{}

// longestRequestID is the longest identifier taken from a request: a
// longer one is replaced, so no one fills the log through the header.
const longestRequestID = 128

// withRequestID is request with its identifier in its context: the one
// it carries, or a new one.
func withRequestID(request *http.Request) (*http.Request, string) {
	identifier := request.Header.Get(string(HeaderRequestID))
	if identifier == "" || len(identifier) > longestRequestID {
		random := make([]byte, 12)
		rand.Read(random)
		identifier = hex.EncodeToString(random)
	}
	return request.WithContext(context.WithValue(request.Context(), requestIDKey{}, identifier)), identifier
}

// RequestID is the identifier of the request from answers, as the log
// names it, or "" when the app has no RequestLog.
func RequestID(from requested) string {
	identifier, _ := from.Request().Context().Value(requestIDKey{}).(string)
	return identifier
}
