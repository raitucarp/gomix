package addon

// The reference tables of the htmx page: every method of the builder and
// every value of its options.

func htmxRequestTable() *HtmlElement {
	return DataTable(
		[]string{"Method", "Attribute", "Takes"},
		[]string{"Get", "hx-get", "the address to fetch"},
		[]string{"Post", "hx-post", "the address to post the element's values to"},
		[]string{"Put", "hx-put", "an address"},
		[]string{"Patch", "hx-patch", "an address"},
		[]string{"Delete", "hx-delete", "an address"},
	)
}

func htmxSelectorTable() *HtmlElement {
	return DataTable(
		[]string{"Selector", "Picks"},
		[]string{`"#result", ".card" (any CSS selector)`, "the first element matching it"},
		[]string{"HtmxThis", "the element itself"},
		[]string{"HtmxClosest(css)", "the nearest ancestor, or the element, matching css"},
		[]string{"HtmxFind(css)", "the first descendant matching css"},
		[]string{"HtmxNext, HtmxNextMatching(css)", "the next sibling, or the next element matching css"},
		[]string{"HtmxPrevious, HtmxPreviousMatching(css)", "the previous sibling, or the previous element matching css"},
	)
}

func htmxTargetTable() *HtmlElement {
	return DataTable(
		[]string{"Method", "Attribute", "What it does"},
		[]string{"Target, TargetThis, TargetNext, TargetPrevious", "hx-target", "the element the response goes into; without it, the element itself"},
		[]string{"Select", "hx-select", "keep only the part of the response matching a CSS selector"},
		[]string{"SelectOutOfBand", "hx-select-oob", "swap other parts of the response into the elements with their ids"},
		[]string{"SwapOutOfBand", "hx-swap-oob", "on an element of a response: replace the element with the same id, wherever it is, or swap into it with a style"},
		[]string{"SwapOutOfBandInto", "hx-swap-oob", "on an element of a response: swap its children into the elements a CSS selector matches, with a style"},
	)
}

func htmxSocketTable() *HtmlElement {
	return DataTable(
		[]string{"Method", "Attribute", "What it does"},
		[]string{"ConnectSocket", "ws-connect, hx-ext", "open a web socket and swap in the HTML it sends"},
		[]string{"SendToSocket", "ws-send", "send the form over the socket, as JSON, when it is triggered"},
		[]string{"ConnectEventStream", "sse-connect, sse-close, hx-ext", "open a stream of server-sent events, closing it on an event when given one"},
		[]string{"SwapOnServerEvent", "sse-swap", "swap in the data of the events named"},
		[]string{"HtmxServerEventOf", "hx-trigger", "send the element's request each time an event comes"},
	)
}

func htmxSwapStyleTable() *HtmlElement {
	return DataTable(
		[]string{"Shortcut", "Value", "The response"},
		[]string{"SwapInnerHTML", "innerHTML", "replaces the target's content (the default)"},
		[]string{"SwapOuterHTML", "outerHTML", "replaces the whole target"},
		[]string{"SwapTextContent", "textContent", "replaces the target's text, as text"},
		[]string{"SwapBeforeBegin", "beforebegin", "goes in before the target"},
		[]string{"SwapAfterBegin", "afterbegin", "goes in at the start of the target"},
		[]string{"SwapBeforeEnd", "beforeend", "goes in at the end of the target"},
		[]string{"SwapAfterEnd", "afterend", "goes in after the target"},
		[]string{"SwapDelete", "delete", "is ignored; the target is removed"},
		[]string{"SwapNone", "none", "is ignored, except its out-of-band parts"},
	)
}

func htmxSwapModifierTable() *HtmlElement {
	return DataTable(
		[]string{"Method", "Writes", "What it does"},
		[]string{"Transition", "transition:true", "run the swap in a view transition"},
		[]string{"SwapDelay", "swap:500ms", "wait before swapping"},
		[]string{"SettleDelay", "settle:1s", "wait between the swap and the settle step"},
		[]string{"IgnoreTitle", "ignoreTitle:true", "keep the response's title out of the page"},
		[]string{"Scroll, ScrollTop, ScrollBottom, ScrollOf", "scroll:top", "scroll the target, or another element, to an edge"},
		[]string{"Show, ShowTop, ShowBottom, ShowOf, ShowNone", "show:top", "scroll the page to show an edge, or not at all"},
		[]string{"FocusScroll, NoFocusScroll", "focus-scroll:true", "scroll to a focused input in the new content, or not"},
	)
}

func htmxEventTable() *HtmlElement {
	return DataTable(
		[]string{"Event", "Shortcut", "Fires"},
		[]string{"HtmxClick, HtmxDoubleClick", "TriggerClick, TriggerDoubleClick", "on a click or a double click"},
		[]string{"HtmxChange, HtmxInput", "TriggerChange, TriggerInput", "when a field's value is committed, or on every change"},
		[]string{"HtmxSubmit", "TriggerSubmit", "when a form is submitted"},
		[]string{"HtmxKeyUp, HtmxKeyDown", "TriggerKeyUp, TriggerKeyDown", "on a key's release or press"},
		[]string{"HtmxMouseEnter, HtmxMouseLeave", "TriggerMouseEnter, TriggerMouseLeave", "when the pointer moves onto or off the element"},
		[]string{"HtmxFocus, HtmxBlur", "TriggerFocus, TriggerBlur", "when the element gets or loses focus"},
		[]string{"HtmxSearch", "TriggerSearch", "on a search field's search"},
		[]string{"HtmxLoad", "TriggerLoad", "when the element is loaded into the page"},
		[]string{"HtmxRevealed", "TriggerRevealed", "when the element scrolls into view"},
		[]string{"HtmxIntersect", "TriggerIntersect", "when the element starts to intersect the viewport"},
		[]string{"HtmxEventOf(name)", "", "any other event, such as htmx:afterSwap or your own"},
	)
}

func htmxTriggerModifierTable() *HtmlElement {
	return DataTable(
		[]string{"Method", "Writes", "What it does"},
		[]string{"Filter", "click[ctrlKey]", "send only when an expression about the event is true"},
		[]string{"Once", "once", "send only the first time"},
		[]string{"Changed", "changed", "send only when the value has changed"},
		[]string{"Delay", "delay:500ms", "wait until the events pause, then send once"},
		[]string{"Throttle", "throttle:1s", "send at most once per interval"},
		[]string{"From, FromThis, FromNext, FromPrevious", "from:body", "listen on other elements"},
		[]string{"FromDocument, FromWindow", "from:document", "listen on the document or the window"},
		[]string{"EventTarget", "target:li", "send only for events whose target matches a CSS selector"},
		[]string{"Consume", "consume", "keep the event from requests on parent elements"},
		[]string{"Queue, QueueFirst, QueueLast, QueueAll, QueueNone", "queue:last", "which events to keep while a request runs"},
		[]string{"Root, Threshold", "root:#list threshold:0.5", "the area and the share of the element Intersect measures"},
	)
}

func htmxParameterTable() *HtmlElement {
	return DataTable(
		[]string{"Method", "Attribute", "What it does"},
		[]string{"Vals", "hx-vals", "add values, written as JSON"},
		[]string{"Headers", "hx-headers", "add headers, written as JSON"},
		[]string{"Include, IncludeThis, IncludeNext, IncludePrevious", "hx-include", "add the values of other elements"},
		[]string{"ParamsAll, ParamsNone, ParamsOnly, ParamsExcept", "hx-params", "choose which parameters to send"},
		[]string{"MultipartEncoding", "hx-encoding", "send multipart/form-data, for file uploads"},
		[]string{"RequestTimeout, RequestWithCredentials, RequestWithoutHeaders", "hx-request", "a timeout, cookies for other origins, no HX- headers"},
	)
}

func htmxHistoryTable() *HtmlElement {
	return DataTable(
		[]string{"Method", "Attribute", "What it does"},
		[]string{"Boost, NoBoost", "hx-boost", "turn links and forms inside into htmx requests, or stop that"},
		[]string{"PushURL, PushURLTo, NoPushURL", "hx-push-url", "push the address, or another, into the history, or not"},
		[]string{"ReplaceURL, ReplaceURLTo, NoReplaceURL", "hx-replace-url", "replace the current history entry, or not"},
		[]string{"NoHistory", "hx-history", "keep the page out of the history cache"},
		[]string{"HistoryElement", "hx-history-elt", "save and restore this element for history, not the body"},
	)
}

func htmxFeedbackTable() *HtmlElement {
	return DataTable(
		[]string{"Method", "Attribute", "What it does"},
		[]string{"Indicator, IndicatorThis, IndicatorNext, IndicatorPrevious", "hx-indicator", "the element that gets the htmx-request class during a request"},
		[]string{"DisabledElement, DisabledElementThis, …Next, …Previous", "hx-disabled-elt", "disable elements during a request"},
		[]string{"Confirm", "hx-confirm", "ask the user before sending"},
		[]string{"Prompt", "hx-prompt", "ask for a value, sent in the HX-Prompt header"},
		[]string{"Validate", "hx-validate", "check the form's fields before sending"},
	)
}

func htmxSyncTable() *HtmlElement {
	return DataTable(
		[]string{"Method", "Writes", "When requests overlap"},
		[]string{"SyncWith, SyncWithThis, SyncWithNext, SyncWithPrevious", "closest form", "the element whose requests this one is ordered with (itself by default)"},
		[]string{"SyncDrop", "drop", "drop this request (the default)"},
		[]string{"SyncAbort", "abort", "drop this one, and abort it when the other is sent"},
		[]string{"SyncReplace", "replace", "abort the running request and send this one"},
		[]string{"SyncQueueFirst, SyncQueueLast, SyncQueueAll", "queue last", "queue the first, the last or every request"},
	)
}

func htmxProcessingTable() *HtmlElement {
	return DataTable(
		[]string{"Method", "Attribute", "What it does"},
		[]string{"Disable", "hx-disable", "htmx ignores the element and its children"},
		[]string{"Preserve", "hx-preserve", "keep the element, by id, when a swap replaces its parent"},
		[]string{"Extensions", "hx-ext", "turn on htmx extensions, such as HtmxExtensionWebSocket"},
		[]string{"Inherit, InheritAll", "hx-inherit", "let children inherit attributes, when inheritance is off"},
		[]string{"Disinherit, DisinheritAll", "hx-disinherit", "stop children inheriting attributes"},
	)
}
