package hyperscript

// Events hyperscript sends as it starts elements, fetches, fails and
// cleans up.
const (
	// EventHyperscriptReady is sent on the document once hyperscript has
	// started the page.
	EventHyperscriptReady HtmlEvent = "hyperscript:ready"
	// EventBeforeInitialize is sent on an element before its script starts.
	EventBeforeInitialize HtmlEvent = "hyperscript:before:init"
	// EventAfterInitialize is sent on an element once its script started.
	EventAfterInitialize HtmlEvent = "hyperscript:after:init"
	// EventBeforeCleanup is sent on an element before its handlers go.
	EventBeforeCleanup HtmlEvent = "hyperscript:before:cleanup"
	// EventAfterCleanup is sent on an element once its handlers are gone.
	EventAfterCleanup HtmlEvent = "hyperscript:after:cleanup"
	// EventParseError is sent when a script cannot be read.
	EventParseError HtmlEvent = "hyperscript:parse-error"
	// EventBeep is sent by Beep and Beeping.
	EventBeep HtmlEvent = "hyperscript:beep"
	// EventException is sent when a command fails and nothing catches it.
	EventException HtmlEvent = "exception"
	// EventFetchBeforeRequest is sent before Fetch asks for a page.
	EventFetchBeforeRequest HtmlEvent = "fetch:beforeRequest"
	// EventFetchAfterResponse is sent once Fetch has an answer.
	EventFetchAfterResponse HtmlEvent = "fetch:afterResponse"
	// EventFetchAfterRequest is sent once Fetch is done.
	EventFetchAfterRequest HtmlEvent = "fetch:afterRequest"
	// EventFetchError is sent when Fetch fails.
	EventFetchError HtmlEvent = "fetch:error"
	// EventFetchAbort is sent when a fetch is called off.
	EventFetchAbort HtmlEvent = "fetch:abort"
)
