package guide

// The addresses and ids of the htmx guide's example.
const (
	// htmxScript is where the htmx guide loads htmx from, on that page
	// alone.
	htmxScript = "https://cdn.jsdelivr.net/npm/htmx.org@" + HtmxVersion + "/dist/htmx.min.js"

	// htmxMorePath is the page the Load more button fetches.
	htmxMorePath = "/guides/htmx/more"
	// htmxMoreId is the id of the list the button picks out of that page.
	htmxMoreId = "guide-htmx-more"
)
