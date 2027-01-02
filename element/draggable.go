package element

// Draggable lets the reader drag the element, writing draggable="true".
// Without it, the browser decides: links and images drag, other elements
// do not.
func (e *HtmlElement) Draggable() *HtmlElement {
	e.AddAttribute("draggable", "true")
	return e
}

// NotDraggable stops the reader dragging the element, such as a link or an
// image, writing draggable="false".
func (e *HtmlElement) NotDraggable() *HtmlElement {
	e.AddAttribute("draggable", "false")
	return e
}
