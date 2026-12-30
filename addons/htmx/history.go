package htmx

// Boost turns the links and forms inside the element into htmx requests
// that swap the body, so navigation needs no full page load: hx-boost.
func (builder *htmx) Boost() *htmx { return builder.attribute("hx-boost", "true") }

// NoBoost turns boosting off inside a boosted element.
func (builder *htmx) NoBoost() *htmx { return builder.attribute("hx-boost", "false") }

// PushURL pushes the request's address into the browser history:
// hx-push-url.
func (builder *htmx) PushURL() *htmx { return builder.attribute("hx-push-url", "true") }

// PushURLTo pushes another address into the browser history.
func (builder *htmx) PushURLTo(address string) *htmx {
	return builder.attribute("hx-push-url", address)
}

// NoPushURL keeps the history as it is, for a boosted link.
func (builder *htmx) NoPushURL() *htmx { return builder.attribute("hx-push-url", "false") }

// ReplaceURL replaces the current history entry with the request's
// address: hx-replace-url.
func (builder *htmx) ReplaceURL() *htmx { return builder.attribute("hx-replace-url", "true") }

// ReplaceURLTo replaces the current history entry with another address.
func (builder *htmx) ReplaceURLTo(address string) *htmx {
	return builder.attribute("hx-replace-url", address)
}

// NoReplaceURL keeps the current history entry.
func (builder *htmx) NoReplaceURL() *htmx { return builder.attribute("hx-replace-url", "false") }

// NoHistory keeps the page out of htmx's history cache, for pages with
// sensitive data: hx-history="false".
func (builder *htmx) NoHistory() *htmx { return builder.attribute("hx-history", "false") }

// HistoryElement makes the element the one htmx saves and restores for
// history, instead of the body: hx-history-elt.
func (builder *htmx) HistoryElement() *htmx {
	builder.element.AddAttributeBool("hx-history-elt")
	return builder
}
