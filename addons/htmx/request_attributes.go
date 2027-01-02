package htmx

import "github.com/raitucarp/gomix"

// The attributes that send a request to an address in the site.
const (
	getAttribute    = "hx-get"
	postAttribute   = "hx-post"
	putAttribute    = "hx-put"
	patchAttribute  = "hx-patch"
	deleteAttribute = "hx-delete"
)

// The attributes that open a connection to an address in the site.
const (
	connectSocketAttribute      = "hx-ws:connect"
	connectEventStreamAttribute = "hx-sse:connect"
)

// A page in another language sends its requests to the same addresses in
// its own language, as its links go, and opens its sockets and event
// streams there too, so the components they send are in its language.
func init() {
	for _, name := range []string{getAttribute, postAttribute, putAttribute, patchAttribute, deleteAttribute, connectSocketAttribute, connectEventStreamAttribute} {
		gomix.RegisterAddressAttribute(name)
	}
}
