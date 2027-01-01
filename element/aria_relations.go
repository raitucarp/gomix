package element

// AriaControls names the elements whose content or presence the element controls.
func (e *HtmlElement) AriaControls(identifiers ...ElementIdentifier) *HtmlElement {
	return e.aria(ariaPropertyControls, joinIdentifiers(identifiers))
}

// AriaDescribedBy names the elements that describe the element.
func (e *HtmlElement) AriaDescribedBy(identifiers ...ElementIdentifier) *HtmlElement {
	return e.aria(ariaPropertyDescribedBy, joinIdentifiers(identifiers))
}

// AriaDetails names the elements that give details of the element.
func (e *HtmlElement) AriaDetails(identifiers ...ElementIdentifier) *HtmlElement {
	return e.aria(ariaPropertyDetails, joinIdentifiers(identifiers))
}

// AriaErrorMessage names the elements that say what is wrong with the value.
func (e *HtmlElement) AriaErrorMessage(identifiers ...ElementIdentifier) *HtmlElement {
	return e.aria(ariaPropertyErrorMessage, joinIdentifiers(identifiers))
}

// AriaFlowTo names the elements to read next.
func (e *HtmlElement) AriaFlowTo(identifiers ...ElementIdentifier) *HtmlElement {
	return e.aria(ariaPropertyFlowTo, joinIdentifiers(identifiers))
}

// AriaLabelledBy names the elements whose text names the element.
func (e *HtmlElement) AriaLabelledBy(identifiers ...ElementIdentifier) *HtmlElement {
	return e.aria(ariaPropertyLabelledBy, joinIdentifiers(identifiers))
}

// AriaOwns names the elements that belong to the element, though they stand elsewhere in the page.
func (e *HtmlElement) AriaOwns(identifiers ...ElementIdentifier) *HtmlElement {
	return e.aria(ariaPropertyOwns, joinIdentifiers(identifiers))
}

// AriaActiveDescendant names the descendant that has focus while the
// element keeps it, such as the highlighted option of a combobox.
func (e *HtmlElement) AriaActiveDescendant(identifier ElementIdentifier) *HtmlElement {
	return e.aria(ariaPropertyActiveDescendant, string(identifier))
}
