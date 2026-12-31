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

// A page in another language sends its requests to the same addresses in
// its own language, as its links go.
func init() {
	for _, name := range []string{getAttribute, postAttribute, putAttribute, patchAttribute, deleteAttribute} {
		gomix.RegisterAddressAttribute(name)
	}
}
