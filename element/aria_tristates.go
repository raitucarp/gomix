package element

// aria-checked and aria-pressed are tristates: true, false or mixed, and
// undefined when left out.

// AriaChecked says a checkbox, radio or switch is checked, writing
// aria-checked="true".
func (e *HtmlElement) AriaChecked() *HtmlElement {
	return e.aria(ariaPropertyChecked, ariaTrue)
}

// AriaNotChecked says a checkbox, radio or switch is not checked, writing
// aria-checked="false".
func (e *HtmlElement) AriaNotChecked() *HtmlElement {
	return e.aria(ariaPropertyChecked, ariaFalse)
}

// AriaCheckedMixed says that some of the items it stands for are checked,
// and some are not, writing aria-checked="mixed".
func (e *HtmlElement) AriaCheckedMixed() *HtmlElement {
	return e.aria(ariaPropertyChecked, ariaMixed)
}

// AriaCheckedUndefined leaves aria-checked out, for an element that cannot
// be checked.
func (e *HtmlElement) AriaCheckedUndefined() *HtmlElement {
	return e.removeAria(ariaPropertyChecked)
}

// AriaPressed says a toggle button is pressed, writing
// aria-pressed="true".
func (e *HtmlElement) AriaPressed() *HtmlElement {
	return e.aria(ariaPropertyPressed, ariaTrue)
}

// AriaNotPressed says a toggle button is not pressed, writing
// aria-pressed="false".
func (e *HtmlElement) AriaNotPressed() *HtmlElement {
	return e.aria(ariaPropertyPressed, ariaFalse)
}

// AriaPressedMixed says that some of the buttons it stands for are
// pressed, and some are not, writing aria-pressed="mixed".
func (e *HtmlElement) AriaPressedMixed() *HtmlElement {
	return e.aria(ariaPropertyPressed, ariaMixed)
}

// AriaPressedUndefined leaves aria-pressed out, for a button that is not a
// toggle button.
func (e *HtmlElement) AriaPressedUndefined() *HtmlElement {
	return e.removeAria(ariaPropertyPressed)
}
