package htmx

// inheritedSuffix marks an attribute the element's descendants inherit,
// as hx-target:inherited.
const inheritedSuffix = ":inherited"

// inheritable are the attributes htmx lets descendants inherit. Requests,
// triggers, validation and connections are the element's own alone.
var inheritable = map[string]bool{
	"hx-boost": true, "hx-confirm": true, "hx-config": true, "hx-disable": true,
	"hx-encoding": true, "hx-headers": true, "hx-include": true, "hx-indicator": true,
	"hx-prompt": true, "hx-push-url": true, "hx-replace-url": true, "hx-select": true,
	"hx-select-oob": true, "hx-swap": true, "hx-sync": true, "hx-target": true, "hx-vals": true,
}

// Inherited has the attributes written after it apply to the element's
// descendants as well as to the element: hx-target:inherited, for one.
// A container can so boost every link inside, or give its buttons one
// target and swap. Requests, triggers, Validate and connections are
// never inherited, and are written as they are.
//
//	Htmx(list).Inherited().Target(Closest("li")).SwapOuterHTML()
func (builder *htmx) Inherited() *htmx {
	builder.inherited = true
	return builder
}
