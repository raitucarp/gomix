package element

// The WAI-ARIA states and properties of the true/false type. Each has a
// method for true and an AriaNot method for false; leaving the attribute
// out means false.

// AriaAtomic has a live region read out whole when part of it changes,
// writing aria-atomic="true".
func (e *HtmlElement) AriaAtomic() *HtmlElement {
	return e.aria(ariaPropertyAtomic, ariaTrue)
}

// AriaNotAtomic has a live region read out only the part that changed,
// writing aria-atomic="false".
func (e *HtmlElement) AriaNotAtomic() *HtmlElement {
	return e.aria(ariaPropertyAtomic, ariaFalse)
}

// AriaBusy says the element is being changed, so assistive technology
// waits for it, writing aria-busy="true".
func (e *HtmlElement) AriaBusy() *HtmlElement {
	return e.aria(ariaPropertyBusy, ariaTrue)
}

// AriaNotBusy says the element is not being changed, writing
// aria-busy="false".
func (e *HtmlElement) AriaNotBusy() *HtmlElement {
	return e.aria(ariaPropertyBusy, ariaFalse)
}

// AriaDisabled says the element cannot be used, writing
// aria-disabled="true".
func (e *HtmlElement) AriaDisabled() *HtmlElement {
	return e.aria(ariaPropertyDisabled, ariaTrue)
}

// AriaNotDisabled says the element can be used, writing
// aria-disabled="false".
func (e *HtmlElement) AriaNotDisabled() *HtmlElement {
	return e.aria(ariaPropertyDisabled, ariaFalse)
}

// AriaModal says a dialog keeps the rest of the page out of reach,
// writing aria-modal="true".
func (e *HtmlElement) AriaModal() *HtmlElement {
	return e.aria(ariaPropertyModal, ariaTrue)
}

// AriaNotModal says a dialog leaves the rest of the page in reach,
// writing aria-modal="false".
func (e *HtmlElement) AriaNotModal() *HtmlElement {
	return e.aria(ariaPropertyModal, ariaFalse)
}

// AriaMultiline says a text box takes more than one line, writing
// aria-multiline="true".
func (e *HtmlElement) AriaMultiline() *HtmlElement {
	return e.aria(ariaPropertyMultiline, ariaTrue)
}

// AriaNotMultiline says a text box takes one line, writing
// aria-multiline="false".
func (e *HtmlElement) AriaNotMultiline() *HtmlElement {
	return e.aria(ariaPropertyMultiline, ariaFalse)
}

// AriaMultiselectable says more than one item can be chosen, writing
// aria-multiselectable="true".
func (e *HtmlElement) AriaMultiselectable() *HtmlElement {
	return e.aria(ariaPropertyMultiselectable, ariaTrue)
}

// AriaNotMultiselectable says one item at most can be chosen, writing
// aria-multiselectable="false".
func (e *HtmlElement) AriaNotMultiselectable() *HtmlElement {
	return e.aria(ariaPropertyMultiselectable, ariaFalse)
}

// AriaReadOnly says the value can be read but not changed, writing
// aria-readonly="true".
func (e *HtmlElement) AriaReadOnly() *HtmlElement {
	return e.aria(ariaPropertyReadOnly, ariaTrue)
}

// AriaNotReadOnly says the value can be changed, writing
// aria-readonly="false".
func (e *HtmlElement) AriaNotReadOnly() *HtmlElement {
	return e.aria(ariaPropertyReadOnly, ariaFalse)
}

// AriaRequired says a value must be given, writing aria-required="true".
func (e *HtmlElement) AriaRequired() *HtmlElement {
	return e.aria(ariaPropertyRequired, ariaTrue)
}

// AriaNotRequired says a value may be left out, writing
// aria-required="false".
func (e *HtmlElement) AriaNotRequired() *HtmlElement {
	return e.aria(ariaPropertyRequired, ariaFalse)
}
