package shortener

import "net/http"

// shareableAddress is the whole address of a short link, with the scheme
// and host the reader used to reach the shortener, so it works when
// copied or scanned on another device.
func shareableAddress(request *http.Request, code string) string {
	scheme := "http"
	if request.TLS != nil || request.Header.Get("X-Forwarded-Proto") == "https" {
		scheme = "https"
	}
	return scheme + "://" + request.Host + ShortRoute.Href(ShortAddress{Code: code})
}
