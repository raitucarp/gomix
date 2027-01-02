package element

// aria-expanded, aria-selected and aria-hidden are true or false, and
// undefined when left out.

// AriaExpanded says what the element controls is shown, writing
// aria-expanded="true".
func (e *HtmlElement) AriaExpanded() *HtmlElement {
	return e.aria(ariaPropertyExpanded, ariaTrue)
}

// AriaNotExpanded says what the element controls is collapsed, writing
// aria-expanded="false", as a closed disclosure button needs.
func (e *HtmlElement) AriaNotExpanded() *HtmlElement {
	return e.aria(ariaPropertyExpanded, ariaFalse)
}

// AriaExpandedUndefined leaves aria-expanded out, for an element that
// controls nothing that expands.
func (e *HtmlElement) AriaExpandedUndefined() *HtmlElement {
	return e.removeAria(ariaPropertyExpanded)
}

// AriaSelected says an option, tab or cell is chosen, writing
// aria-selected="true".
func (e *HtmlElement) AriaSelected() *HtmlElement {
	return e.aria(ariaPropertySelected, ariaTrue)
}

// AriaNotSelected says an option, tab or cell can be chosen but is not,
// writing aria-selected="false".
func (e *HtmlElement) AriaNotSelected() *HtmlElement {
	return e.aria(ariaPropertySelected, ariaFalse)
}

// AriaSelectedUndefined leaves aria-selected out, for an element that
// cannot be chosen.
func (e *HtmlElement) AriaSelectedUndefined() *HtmlElement {
	return e.removeAria(ariaPropertySelected)
}

// AriaHidden hides the element from assistive technology, such as a
// decorative icon, writing aria-hidden="true".
func (e *HtmlElement) AriaHidden() *HtmlElement {
	return e.aria(ariaPropertyHidden, ariaTrue)
}

// AriaNotHidden shows the element to assistive technology as if it were
// drawn, writing aria-hidden="false".
func (e *HtmlElement) AriaNotHidden() *HtmlElement {
	return e.aria(ariaPropertyHidden, ariaFalse)
}

// AriaHiddenUndefined leaves aria-hidden out, so assistive technology
// shows the element when the browser draws it.
func (e *HtmlElement) AriaHiddenUndefined() *HtmlElement {
	return e.removeAria(ariaPropertyHidden)
}
