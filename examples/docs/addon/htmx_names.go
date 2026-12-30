package addon

// The addresses and ids of the htmx page's examples.
const (
	// htmxVersion is the htmx release the htmx page loads: the one
	// HtmxAddon loads by default.
	htmxVersion = HtmxVersion
	// htmxScript is where the htmx page loads htmx from; WebAddons(HtmxAddon)
	// would load it on every page of the site.
	htmxScript = "https://cdn.jsdelivr.net/npm/htmx.org@" + htmxVersion + "/dist/htmx.min.js"

	htmxGreetingPath = "/addons/htmx/greeting"
	htmxGreetingId   = "addon-htmx-greeting"
	// htmxItemAttribute marks the list item of the greeting page; it has
	// no id, so the swap examples can add it to a list many times.
	htmxItemAttribute = "data-addon-htmx-item"
	htmxItemSelector  = "[" + htmxItemAttribute + "]"

	htmxResultId   = "addon-htmx-result"
	htmxListId     = "addon-htmx-list"
	htmxTypedId    = "addon-htmx-typed"
	htmxFeedbackId = "addon-htmx-feedback"
	htmxSpinnerId  = "addon-htmx-spinner"
)
