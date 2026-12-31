package site

// SiteSection is a part of the site, with its own place in the navigation.
type SiteSection struct {
	Title string
	Path  LocationPath
	// Summary says what the section holds, on its gallery card.
	Summary string
	// Tagline says it in a few words, under its title in the navigation.
	Tagline string
}

// The site's sections, in navigation order.
var (
	GettingStarted = SiteSection{Title: "Start", Path: "/start/", Summary: "Install gomix, build a first page and learn how an app is put together.", Tagline: "Install gomix and build a first page"}
	Guides         = SiteSection{Title: "Guides", Path: "/guides/", Summary: "One topic each, in depth: themes, palettes, recipes, fonts, htmx, interactivity and more.", Tagline: "One topic each, in depth"}
	Tutorials      = SiteSection{Title: "Tutorials", Path: "/tutorials/", Summary: "Build complete apps step by step, from the first line to a site you can ship.", Tagline: "Whole apps, step by step"}
	Elements       = SiteSection{Title: "Elements", Path: "/elements/", Summary: "Every HTML element as a typed Go function: text, forms, media, tables and more, with live examples.", Tagline: "Every HTML element, typed"}
	Styles         = SiteSection{Title: "Styles", Path: "/styles/", Summary: "Utilities, variants and theme tokens, and the CSS every utility writes, group by group.", Tagline: "Utilities, variants and theme tokens"}
	Components     = SiteSection{Title: "Components", Path: "/components/", Summary: "Every component, live: buttons, forms, overlays, data display and more.", Tagline: "Accessible components, live"}
	Templates      = SiteSection{Title: "Templates", Path: "/templates/", Summary: "Whole pages made of components: sign-in, pricing, a dashboard and settings, live in a frame you can resize.", Tagline: "Whole pages made of components"}
	Icons          = SiteSection{Title: "Icons", Path: "/icons/", Summary: "Thirty-nine icon sets as typed Go functions, searchable by name.", Tagline: "Thirty-nine icon sets, typed"}
	Addons         = SiteSection{Title: "Addons", Path: "/addons/", Summary: "Syntax highlighting, motion, htmx, Alpine.js, hyperscript, Google Fonts and more.", Tagline: "Highlighting, motion, htmx and more"}
	Reference      = SiteSection{Title: "Reference", Path: "/reference/", Summary: "Every package, type and function, straight from the Go source.", Tagline: "Every package, from the Go source"}
)

var sections = []SiteSection{GettingStarted, Guides, Tutorials, Elements, Styles, Components, Templates, Icons, Addons, Reference}
