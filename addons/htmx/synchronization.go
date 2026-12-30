package htmx

// synchronization is the value of hx-sync.
type synchronization struct {
	selector Selector
	strategy SyncStrategy
}

// writeSync rewrites hx-sync; without SyncWith, the element synchronizes
// with itself.
func (builder *htmx) writeSync() *htmx {
	selector := builder.sync.selector
	if selector == "" {
		selector = This
	}
	value := string(selector)
	if builder.sync.strategy != "" {
		value += ":" + string(builder.sync.strategy)
	}
	return builder.attribute("hx-sync", value)
}

// SyncWith orders this element's requests with those of selector, such as
// the closest form: hx-sync.
func (builder *htmx) SyncWith(selector Selector) *htmx {
	builder.sync.selector = selector
	return builder.writeSync()
}

// Sync chooses what happens when requests overlap: hx-sync.
func (builder *htmx) Sync(strategy SyncStrategy) *htmx {
	builder.sync.strategy = strategy
	return builder.writeSync()
}
