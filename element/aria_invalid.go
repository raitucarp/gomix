package element

// aria-invalid is false when left out, true, or the kind of mistake the
// value has: grammar or spelling.

// AriaInvalid says the value is wrong, writing aria-invalid="true".
func (e *HtmlElement) AriaInvalid() *HtmlElement {
	return e.aria(ariaPropertyInvalid, ariaTrue)
}

// AriaNotInvalid says the value is not wrong, writing
// aria-invalid="false".
func (e *HtmlElement) AriaNotInvalid() *HtmlElement {
	return e.aria(ariaPropertyInvalid, ariaFalse)
}

// AriaInvalidGrammar says the value has a grammatical error, writing
// aria-invalid="grammar".
func (e *HtmlElement) AriaInvalidGrammar() *HtmlElement {
	return e.aria(ariaPropertyInvalid, ariaInvalidGrammar)
}

// AriaInvalidSpelling says the value has a spelling mistake, writing
// aria-invalid="spelling".
func (e *HtmlElement) AriaInvalidSpelling() *HtmlElement {
	return e.aria(ariaPropertyInvalid, ariaInvalidSpelling)
}
