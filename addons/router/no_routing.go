package router

// NoRouting makes the links in the element load their pages the ordinary
// way, with a full reload, such as a link to a page that runs scripts of
// its own as it loads. Links to other sites, links that open elsewhere and
// downloads always do.
func (navigation *Navigation) NoRouting() *Navigation {
	return navigation.set("data-router", "off")
}
