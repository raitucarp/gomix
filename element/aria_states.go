package element

import "strconv"

// AriaAtomic says whether a live region is read out whole when part of it changes.
func (e *HtmlElement) AriaAtomic(state bool) *HtmlElement {
	return e.aria(ariaPropertyAtomic, strconv.FormatBool(state))
}

// AriaBusy says whether the element is being changed, so assistive technology waits for it.
func (e *HtmlElement) AriaBusy(state bool) *HtmlElement {
	return e.aria(ariaPropertyBusy, strconv.FormatBool(state))
}

// AriaDisabled says whether the element can be used.
func (e *HtmlElement) AriaDisabled(state bool) *HtmlElement {
	return e.aria(ariaPropertyDisabled, strconv.FormatBool(state))
}

// AriaExpanded says whether what the element controls is shown.
func (e *HtmlElement) AriaExpanded(state bool) *HtmlElement {
	return e.aria(ariaPropertyExpanded, strconv.FormatBool(state))
}

// AriaHidden hides the element from assistive technology, or shows it again.
func (e *HtmlElement) AriaHidden(state bool) *HtmlElement {
	return e.aria(ariaPropertyHidden, strconv.FormatBool(state))
}

// AriaModal says whether a dialog keeps the rest of the page out of reach.
func (e *HtmlElement) AriaModal(state bool) *HtmlElement {
	return e.aria(ariaPropertyModal, strconv.FormatBool(state))
}

// AriaMultiline says whether a text box takes more than one line.
func (e *HtmlElement) AriaMultiline(state bool) *HtmlElement {
	return e.aria(ariaPropertyMultiline, strconv.FormatBool(state))
}

// AriaMultiselectable says whether more than one item can be chosen.
func (e *HtmlElement) AriaMultiselectable(state bool) *HtmlElement {
	return e.aria(ariaPropertyMultiselectable, strconv.FormatBool(state))
}

// AriaReadOnly says whether the value can be read but not changed.
func (e *HtmlElement) AriaReadOnly(state bool) *HtmlElement {
	return e.aria(ariaPropertyReadOnly, strconv.FormatBool(state))
}

// AriaRequired says whether a value must be given.
func (e *HtmlElement) AriaRequired(state bool) *HtmlElement {
	return e.aria(ariaPropertyRequired, strconv.FormatBool(state))
}

// AriaSelected says whether an option, tab or cell is chosen.
func (e *HtmlElement) AriaSelected(state bool) *HtmlElement {
	return e.aria(ariaPropertySelected, strconv.FormatBool(state))
}

// AriaChecked says whether a checkbox, radio or switch is checked.
func (e *HtmlElement) AriaChecked(state bool) *HtmlElement {
	return e.aria(ariaPropertyChecked, strconv.FormatBool(state))
}

// AriaCheckedMixed says that some of the items it stands for are checked, and some are not.
func (e *HtmlElement) AriaCheckedMixed() *HtmlElement {
	return e.aria(ariaPropertyChecked, ariaMixed)
}

// AriaPressed says whether a toggle button is pressed.
func (e *HtmlElement) AriaPressed(state bool) *HtmlElement {
	return e.aria(ariaPropertyPressed, strconv.FormatBool(state))
}

// AriaPressedMixed says that some of the buttons it stands for are pressed, and some are not.
func (e *HtmlElement) AriaPressedMixed() *HtmlElement {
	return e.aria(ariaPropertyPressed, ariaMixed)
}

// AriaInvalid says whether the value is wrong.
func (e *HtmlElement) AriaInvalid(state bool) *HtmlElement {
	return e.aria(ariaPropertyInvalid, strconv.FormatBool(state))
}

// AriaInvalidGrammar says the value has a grammatical error.
func (e *HtmlElement) AriaInvalidGrammar() *HtmlElement {
	return e.aria(ariaPropertyInvalid, ariaInvalidGrammar)
}

// AriaInvalidSpelling says the value has a spelling mistake.
func (e *HtmlElement) AriaInvalidSpelling() *HtmlElement {
	return e.aria(ariaPropertyInvalid, ariaInvalidSpelling)
}

// The values of states that are more than true or false.
const (
	ariaMixed           = "mixed"
	ariaInvalidGrammar  = "grammar"
	ariaInvalidSpelling = "spelling"
)
