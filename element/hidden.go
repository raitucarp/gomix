package element

// Hidden hides the element: it is not shown and not read, writing hidden.
func (e *HtmlElement) Hidden() *HtmlElement {
	e.AddAttribute("hidden", "")
	return e
}

// HiddenUntilFound hides the element until the reader finds its text with
// the browser's search, or follows a link to it, which shows it, writing
// hidden="until-found".
func (e *HtmlElement) HiddenUntilFound() *HtmlElement {
	e.AddAttribute("hidden", "until-found")
	return e
}
