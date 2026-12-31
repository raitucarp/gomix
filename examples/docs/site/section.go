package site

// SiteSection is a part of the site, with its own place in the navigation.
type SiteSection struct {
	Title string
	Path  LocationPath
	// Summary says what the section holds, on its gallery card.
	Summary string
}

// The site's sections, in navigation order.
var (
	GettingStarted = SiteSection{Title: "Start", Path: "/start/", Summary: "Install gomix, build a first page and learn how an app is put together."}
	Guides         = SiteSection{Title: "Guides", Path: "/guides/", Summary: "One topic each, in depth: themes, palettes, recipes, fonts, htmx, interactivity and more."}
	Tutorials      = SiteSection{Title: "Tutorials", Path: "/tutorials/", Summary: "Build complete apps step by step, from the first line to a site you can ship."}
	Elements       = SiteSection{Title: "Elements", Path: "/elements/", Summary: "Every HTML element as a typed Go function: text, forms, media, tables and more, with live examples."}
	Styles         = SiteSection{Title: "Styles", Path: "/styles/", Summary: "Utilities, variants and theme tokens, and the CSS every utility writes, group by group."}
	Components     = SiteSection{Title: "Components", Path: "/components/", Summary: "Every component, live: buttons, forms, overlays, data display and more."}
	Templates      = SiteSection{Title: "Templates", Path: "/templates/", Summary: "Whole pages made of components: sign-in, pricing, a dashboard and settings, live in a frame you can resize."}
	Icons          = SiteSection{Title: "Icons", Path: "/icons/", Summary: "Thirty-nine icon sets as typed Go functions, searchable by name."}
	Addons         = SiteSection{Title: "Addons", Path: "/addons/", Summary: "Syntax highlighting, motion, htmx, Alpine.js, hyperscript, Google Fonts and more."}
	Reference      = SiteSection{Title: "Reference", Path: "/reference/", Summary: "Every package, type and function, straight from the Go source."}
)

var sections = []SiteSection{GettingStarted, Guides, Tutorials, Elements, Styles, Components, Templates, Icons, Addons, Reference}
