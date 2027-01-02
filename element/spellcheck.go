package element

// Spellcheck has the browser check the spelling of the element's text,
// writing spellcheck="true".
func (e *HtmlElement) Spellcheck() *HtmlElement {
	e.AddAttribute("spellcheck", "true")
	return e
}

// NoSpellcheck stops the browser checking the spelling of the element's
// text, such as a code, a name or a password, writing spellcheck="false".
func (e *HtmlElement) NoSpellcheck() *HtmlElement {
	e.AddAttribute("spellcheck", "false")
	return e
}

// InheritSpellcheck leaves spellcheck out, so the browser checks the
// element's spelling as it does by default, which follows the element's
// parent.
func (e *HtmlElement) InheritSpellcheck() *HtmlElement {
	e.RemoveAttribute("spellcheck")
	return e
}
