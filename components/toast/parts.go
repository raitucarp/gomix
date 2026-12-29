package toast

// The parts of a toast and its toaster, each a class and data-part on its
// element.
const (
	partGroup       = "group"
	partIndicator   = "indicator"
	partContent     = "content"
	partTitle       = "title"
	partDescription = "description"
)

// Attributes the toaster script (scripts/gomixToaster.js) acts on.
const (
	// triggerAttribute holds, on a Trigger, the toast it creates.
	triggerAttribute = "data-toast"
	// typeAttribute marks each type's glyph in a toast's indicator.
	typeAttribute = "data-toast-type"
	// actionAttribute holds, on an action button, the event it sends.
	actionAttribute = "data-toast-action"
	// closeAttribute marks a toast's close button.
	closeAttribute = "data-toast-close"
)
