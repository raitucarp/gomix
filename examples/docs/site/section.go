package site

// SiteSection is a part of the site, with its own place in the navigation.
type SiteSection struct {
	Title string
	Path  LocationPath
}

// The site's sections, in navigation order.
var (
	GettingStarted = SiteSection{Title: "Getting started", Path: "/"}
	Guides         = SiteSection{Title: "Guides", Path: "/guides/"}
	Tutorials      = SiteSection{Title: "Tutorials", Path: "/tutorials/"}
	Components     = SiteSection{Title: "Components", Path: "/components/"}
	Icons          = SiteSection{Title: "Icons", Path: "/icons/"}
	Addons         = SiteSection{Title: "Addons", Path: "/addons/"}
	Reference      = SiteSection{Title: "Reference", Path: "/reference/"}
)

var sections = []SiteSection{GettingStarted, Guides, Tutorials, Components, Icons, Addons, Reference}
