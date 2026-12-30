package htmx

import "strings"

// Target is the element the response goes into: hx-target. Without it the
// response goes into the element itself.
func (builder *htmx) Target(selector Selector) *htmx {
	return builder.attribute("hx-target", string(selector))
}

// Select keeps only the part of the response matching css: hx-select.
func (builder *htmx) Select(css string) *htmx { return builder.attribute("hx-select", css) }

// SelectOutOfBand swaps other parts of the response into the page, each
// into the element with the same id: hx-select-oob. A selector may name
// its own target and swap after a colon, such as "#alert:afterbegin".
func (builder *htmx) SelectOutOfBand(selectors ...string) *htmx {
	return builder.attribute("hx-select-oob", strings.Join(selectors, ","))
}

// SwapOutOfBand marks an element of a response to replace the element with
// the same id, wherever it is on the page: hx-swap-oob.
func (builder *htmx) SwapOutOfBand() *htmx { return builder.attribute("hx-swap-oob", "true") }
