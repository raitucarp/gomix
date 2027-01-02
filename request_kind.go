package gomix

import (
	"mime"
	"net/http"
	"strings"
)

// isPageRequest is whether request is a browser loading a page, which can
// be sent elsewhere, rather than a script or an API client, which wants
// an answer it can read: htmx and requests that do not accept HTML are
// the latter.
func isPageRequest(request *http.Request) bool {
	if fromHtmx(request) {
		return false
	}
	for accepted := range strings.SplitSeq(request.Header.Get(string(HeaderAccept)), ",") {
		mediaType, _, err := mime.ParseMediaType(strings.TrimSpace(accepted))
		if err == nil && (MediaType(mediaType) == MediaTypeHTML || mediaType == "application/xhtml+xml") {
			return true
		}
	}
	return false
}
