package splitter

import (
	"github.com/raitucarp/gomix/addons/alpinejs"
	"github.com/raitucarp/gomix/element"
)

// ResizeTriggerComponent is the handle between two panels that resizes
// them: a focusable separator whose value is the size of the panel before
// it.
type ResizeTriggerComponent struct {
	element *element.HtmlElement
}

// ResizeTrigger renders a resize trigger. Put one between each pair of
// panels.
func ResizeTrigger() *ResizeTriggerComponent {
	theElement := element.Div().Element()
	recipe.Part(theElement, partResizeTrigger)
	theElement.Role("separator")
	theElement.TabIndex(0)
	alpinejs.Alpine(theElement).BindObject(string(resizeTriggerBinding))

	indicator := element.Span().Element()
	recipe.Part(indicator, partIndicator)
	theElement.Children(indicator)
	return &ResizeTriggerComponent{element: theElement}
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
func (trigger *ResizeTriggerComponent) Element() *element.HtmlElement { return trigger.element }
