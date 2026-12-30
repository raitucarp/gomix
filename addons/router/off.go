package router

import "github.com/raitucarp/gomix/element"

// Off makes the links inside region load their pages the ordinary way,
// with a full reload, such as a link to a page that runs scripts of its
// own when it loads. Links to other sites, links that open elsewhere and
// downloads always do.
func Off(region *element.HtmlElement) {
	region.AddAttribute("data-router", "off")
}
