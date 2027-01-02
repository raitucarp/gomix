package htmx

import (
	"net/url"
	"strings"
)

// elementID is the id in the way htmx names an element in a header, such
// as HX-Target: the tag and the id escaped for an address, after a #, as
// "div#results", or the tag alone, as "div", for an element without one,
// whose id is "".
func elementID(named string) string {
	_, id, found := strings.Cut(named, "#")
	if !found {
		return ""
	}
	unescaped, err := url.PathUnescape(id)
	if err != nil {
		return id
	}
	return unescaped
}
