package element

// Popover makes the element a popover the browser shows on top of the
// page, and hides when the reader clicks outside it, presses Escape or
// opens another, writing popover (the auto state).
func (e *HtmlElement) Popover() *HtmlElement {
	e.AddAttribute("popover", "")
	return e
}

// PopoverManual makes the element a popover that stays open until a
// button or a script hides it, writing popover="manual".
func (e *HtmlElement) PopoverManual() *HtmlElement {
	e.AddAttribute("popover", "manual")
	return e
}

// PopoverHint makes the element a popover for a hint, such as a tooltip,
// that opens over other popovers without closing them, writing
// popover="hint".
func (e *HtmlElement) PopoverHint() *HtmlElement {
	e.AddAttribute("popover", "hint")
	return e
}
