package splitter

// ResizeTriggerComponent is the handle between two panels that resizes
// them: a focusable separator whose value is the size of the panel before
// it.
type ResizeTriggerComponent struct {
	element *HtmlElement
}

// ResizeTrigger renders a resize trigger. Put one between each pair of
// panels.
func ResizeTrigger() *ResizeTriggerComponent {
	element := Div().Element()
	recipe.Part(element, partResizeTrigger)
	element.Role("separator")
	element.TabIndex(0)
	Alpine(element).BindObject(string(resizeTriggerBinding))

	indicator := Span().Element()
	recipe.Part(indicator, partIndicator)
	element.Children(indicator)
	return &ResizeTriggerComponent{element: element}
}

// Label names what the trigger resizes, as in "Resize sidebar".
func (trigger *ResizeTriggerComponent) Label(label string) *ResizeTriggerComponent {
	trigger.element.Aria("label", label)
	return trigger
}

// Disabled keeps the panels either side at their sizes: the trigger
// leaves the focus order and ignores the pointer.
func (trigger *ResizeTriggerComponent) Disabled() *ResizeTriggerComponent {
	trigger.element.AddAttributeBool("data-disabled")
	trigger.element.Aria("disabled", "true")
	trigger.element.RemoveAttribute("tabindex")
	return trigger
}

// Element returns the trigger's element.
func (trigger *ResizeTriggerComponent) Element() *HtmlElement { return trigger.element }
