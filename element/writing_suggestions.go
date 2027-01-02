package element

// WritingSuggestions lets the browser suggest how to finish what the
// reader types, writing writingsuggestions="true".
func (e *HtmlElement) WritingSuggestions() *HtmlElement {
	e.AddAttribute("writingsuggestions", "true")
	return e
}

// NoWritingSuggestions stops the browser suggesting how to finish what the
// reader types, writing writingsuggestions="false".
func (e *HtmlElement) NoWritingSuggestions() *HtmlElement {
	e.AddAttribute("writingsuggestions", "false")
	return e
}

// InheritWritingSuggestions leaves writingsuggestions out, so the element
// suggests as its parent does.
func (e *HtmlElement) InheritWritingSuggestions() *HtmlElement {
	e.RemoveAttribute("writingsuggestions")
	return e
}
