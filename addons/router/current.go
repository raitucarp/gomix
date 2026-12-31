package router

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
