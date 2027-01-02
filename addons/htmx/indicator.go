package htmx

// Indicator is the element that gets the htmx-request class while the
// request is in flight, instead of the element itself: hx-indicator.
// An element with the htmx-indicator class shows only then.
func (builder *htmx) Indicator(selector Selector) *htmx {
	return builder.attribute("hx-indicator", string(selector))
}

// Disable disables the elements, such as the button itself, while the
// request is in flight: hx-disable.
func (builder *htmx) Disable(selector Selector) *htmx {
	return builder.attribute("hx-disable", string(selector))
}
