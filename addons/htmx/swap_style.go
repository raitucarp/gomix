package htmx

// SwapStyle is how the response goes into the target: the first word of
// hx-swap.
type SwapStyle string

const (
	// SwapInnerHTML replaces the target's content; htmx's default.
	SwapInnerHTML SwapStyle = "innerHTML"
	// SwapOuterHTML replaces the whole target.
	SwapOuterHTML SwapStyle = "outerHTML"
	// SwapTextContent replaces the target's text, without parsing HTML.
	SwapTextContent SwapStyle = "textContent"
	// SwapBeforeBegin inserts before the target.
	SwapBeforeBegin SwapStyle = "beforebegin"
	// SwapAfterBegin inserts at the start of the target's content.
	SwapAfterBegin SwapStyle = "afterbegin"
	// SwapBeforeEnd inserts at the end of the target's content.
	SwapBeforeEnd SwapStyle = "beforeend"
	// SwapAfterEnd inserts after the target.
	SwapAfterEnd SwapStyle = "afterend"
	// SwapDelete removes the target, whatever the response.
	SwapDelete SwapStyle = "delete"
	// SwapNone leaves the target alone; out-of-band parts still swap.
	SwapNone SwapStyle = "none"
)
