package element

import "strings"

// AutoCapitalize sets how text typed into the element is capitalised on
// virtual keyboards.
func (e *HtmlElement) AutoCapitalize(capitalize AutoCapitalize) *HtmlElement {
	e.AddAttribute("autocapitalize", string(capitalize))
	return e
}

// AutoCorrect sets whether the browser may correct spelling as the reader
// types.
func (e *HtmlElement) AutoCorrect(correct bool) *HtmlElement {
	if correct {
		e.AddAttribute("autocorrect", "on")
	} else {
		e.AddAttribute("autocorrect", "off")
	}
	return e
}

// AutoFocus focuses the element when the page or its dialog opens.
func (e *HtmlElement) AutoFocus() *HtmlElement {
	e.AddAttributeBool("autofocus")
	return e
}

// Is makes the element the customised built-in element of that name.
func (e *HtmlElement) Is(name string) *HtmlElement {
	e.AddAttribute("is", name)
	return e
}

// ItemScope starts a microdata item.
func (e *HtmlElement) ItemScope() *HtmlElement {
	e.AddAttributeBool("itemscope")
	return e
}

// ItemType sets the vocabulary of a microdata item, such as
// https://schema.org/Person.
func (e *HtmlElement) ItemType(urls ...string) *HtmlElement {
	e.AddAttribute("itemtype", strings.Join(urls, " "))
	return e
}

// ItemId sets the global identifier of a microdata item.
func (e *HtmlElement) ItemId(id string) *HtmlElement {
	e.AddAttribute("itemid", id)
	return e
}

// ItemProp sets the microdata properties the element's content gives.
func (e *HtmlElement) ItemProp(names ...string) *HtmlElement {
	e.AddAttribute("itemprop", strings.Join(names, " "))
	return e
}

// ItemRef sets the ids of elements elsewhere that give properties to this
// item.
func (e *HtmlElement) ItemRef(ids ...string) *HtmlElement {
	e.AddAttribute("itemref", strings.Join(ids, " "))
	return e
}

// Nonce sets a one-time number a content security policy lets through.
func (e *HtmlElement) Nonce(value string) *HtmlElement {
	e.AddAttribute("nonce", value)
	return e
}

// Slot sets the slot of a shadow root the element goes into.
func (e *HtmlElement) Slot(name string) *HtmlElement {
	e.AddAttribute("slot", name)
	return e
}

// WritingSuggestions sets whether the browser may suggest how to finish
// what the reader types.
func (e *HtmlElement) WritingSuggestions(suggest bool) *HtmlElement {
	if suggest {
		e.AddAttribute("writingsuggestions", "true")
	} else {
		e.AddAttribute("writingsuggestions", "false")
	}
	return e
}
