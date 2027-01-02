package htmx

// Event is what makes an element send its request: a DOM event, or one of
// htmx's own (Load, Revealed, Intersect).
type Event string

const (
	// Click is a click; the default for most elements.
	Click Event = "click"
	// DoubleClick is a double click.
	DoubleClick Event = "dblclick"
	// Change is a field's committed change; the default for inputs,
	// textareas and selects.
	Change Event = "change"
	// Submit is a form's submission; the default for forms.
	Submit Event = "submit"
	// Input is every change to a field's value, as it is typed.
	Input Event = "input"
	// KeyUp is a key's release.
	KeyUp Event = "keyup"
	// KeyDown is a key's press.
	KeyDown Event = "keydown"
	// MouseEnter is the pointer moving onto the element.
	MouseEnter Event = "mouseenter"
	// MouseLeave is the pointer moving off the element.
	MouseLeave Event = "mouseleave"
	// Focus is the element getting focus.
	Focus Event = "focus"
	// Blur is the element losing focus.
	Blur Event = "blur"
	// FocusIn is the element or one inside it getting focus; unlike
	// Focus, it bubbles up from children.
	FocusIn Event = "focusin"
	// TouchStart is a finger touching the element.
	TouchStart Event = "touchstart"
	// Search is a search field's search, or its clearing.
	Search Event = "search"
	// Load is htmx's event for the element being loaded into the page.
	Load Event = "load"
	// Revealed is htmx's event for the element scrolling into view.
	Revealed Event = "revealed"
	// Intersect is htmx's event for the element starting to intersect the
	// viewport, or the root given with Root.
	Intersect Event = "intersect"
)

// EventOf is any other event, such as a custom event or one of htmx's
// events like "htmx:after:swap".
func EventOf(name string) Event { return Event(name) }
