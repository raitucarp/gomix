package router

import (
	"strings"

	"github.com/raitucarp/gomix"
)

// Current says on which pages a link is the current one.
type Current string

const (
	// CurrentPage marks a link current on the page it points to.
	CurrentPage Current = "page"
	// CurrentSection marks a link current on every page under the address
	// it points to, such as a section's link in a site's top bar.
	CurrentSection Current = "section"
)

// Current keeps a link marked current, with aria-current, as the router
// moves between pages that leave the link where it is. Mark it current on
// the page it points to as well, for the first load.
func (navigation *Navigation) Current(current Current) *Navigation {
	return navigation.set("data-router-current", string(current))
}

// CurrentUnder keeps any element, such as the button that opens a menu of
// sections, marked current with aria-current on every page under one of
// the addresses, as the router moves between pages that leave it where it
// is. Mark it current on such a page as well, for the first load.
func (navigation *Navigation) CurrentUnder(addresses ...string) *Navigation {
	navigation.set("data-router-current", string(CurrentSection))
	return navigation.set(addressesAttribute, strings.Join(addresses, " "))
}

// addressesAttribute lists the addresses CurrentUnder follows.
const addressesAttribute = "data-router-addresses"

// A page in another language follows the same addresses in its own
// language, as its links go.
func init() { gomix.RegisterAddressAttribute(addressesAttribute) }
