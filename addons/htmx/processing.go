package htmx

// Ignore stops htmx from processing the element and its descendants:
// hx-ignore.
func (builder *htmx) Ignore() *htmx { return builder.flag("hx-ignore") }

// Preserve keeps the element as it is when a swap replaces its parent; it
// needs an id: hx-preserve.
func (builder *htmx) Preserve() *htmx { return builder.flag("hx-preserve") }
