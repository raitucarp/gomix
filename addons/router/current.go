package router

import "github.com/raitucarp/gomix/element"

// currentAttribute asks router.js to keep a link's aria-current in step
// with the page on show.
const currentAttribute = "data-router-current"

// CurrentPage keeps link marked as the current page, with aria-current,
// on the page it points to and on no other, as the router moves between
// pages that leave the link where it is. Mark it on the page it points to
// as well, for the first load.
func CurrentPage(link *element.HtmlElement) {
	link.AddAttribute(currentAttribute, "page")
}

// CurrentSection keeps link marked as current on every page under the
// address it points to, such as a section's link in a site's top bar.
func CurrentSection(link *element.HtmlElement) {
	link.AddAttribute(currentAttribute, "section")
}
