package addon

// The addresses and ids of the htmx page's example.
const (
	// htmxVersion is the htmx release the htmx page loads.
	htmxVersion = "2.0.4"
	// htmxScript is where the htmx page loads htmx from; WebAddons(HtmxAddon)
	// would load it on every page of the site.
	htmxScript = "https://cdn.jsdelivr.net/npm/htmx.org@" + htmxVersion + "/dist/htmx.min.js"

	htmxGreetingPath = "/addons/htmx/greeting"
	htmxGreetingId   = "addon-htmx-greeting"
	htmxResultId     = "addon-htmx-result"
)
