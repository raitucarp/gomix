package element

// ContentEditable lets the reader edit the element's content, with its
// formatting, writing contenteditable="true".
func (e *HtmlElement) ContentEditable() *HtmlElement {
	e.AddAttribute("contenteditable", "true")
	return e
}

// ContentEditablePlainTextOnly lets the reader edit the element's text
// but not format it, so pasted text loses its formatting, writing
// contenteditable="plaintext-only".
func (e *HtmlElement) ContentEditablePlainTextOnly() *HtmlElement {
	e.AddAttribute("contenteditable", "plaintext-only")
	return e
}

// NotContentEditable stops the reader editing the element's content, even
// inside an element that can be edited, writing contenteditable="false".
func (e *HtmlElement) NotContentEditable() *HtmlElement {
	e.AddAttribute("contenteditable", "false")
	return e
}

// InheritContentEditable leaves contenteditable out, so the element can be
// edited when its parent can.
func (e *HtmlElement) InheritContentEditable() *HtmlElement {
	e.RemoveAttribute("contenteditable")
	return e
}
