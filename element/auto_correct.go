package element

// AutoCorrect lets the browser correct spelling as the reader types,
// writing autocorrect="on".
func (e *HtmlElement) AutoCorrect() *HtmlElement {
	e.AddAttribute("autocorrect", "on")
	return e
}

// NoAutoCorrect stops the browser correcting what the reader types, such
// as a name, an address or a code, writing autocorrect="off".
func (e *HtmlElement) NoAutoCorrect() *HtmlElement {
	e.AddAttribute("autocorrect", "off")
	return e
}

// InheritAutoCorrect leaves autocorrect out, so the element corrects
// spelling as its form or its parent says.
func (e *HtmlElement) InheritAutoCorrect() *HtmlElement {
	e.RemoveAttribute("autocorrect")
	return e
}
