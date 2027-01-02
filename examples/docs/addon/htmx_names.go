package addon

// The addresses and ids of the htmx page's examples.
const (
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
