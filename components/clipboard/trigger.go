package clipboard

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/element"
)

// TriggerComponent is the button that copies the clipboard's value.
type TriggerComponent struct {
	element *element.HtmlElement
}

// Trigger renders the button that copies the clipboard's value, showing
// children, or an Indicator when there are none.
func Trigger(children ...components.IsComponent) *TriggerComponent {
	element := element.Button().Type(element.ButtonTypeButton).Element()
	recipe.Part(element, partTrigger)
	element.AriaTranslation("label", messages.Messages.CopyToClipboard())
	if len(children) == 0 {
		children = []components.IsComponent{Indicator()}
	}
	for _, child := range children {
		element.Children(child.Element())
	}
	return &TriggerComponent{element: element}
}

// Label names the button for assistive technology; it is "Copy to
// clipboard" by default. A trigger showing its own words needs none.
func (trigger *TriggerComponent) Label(text string) *TriggerComponent {
	trigger.element.Aria("label", text)
	return trigger
}

// Disabled keeps the button from copying.
func (trigger *TriggerComponent) Disabled() *TriggerComponent {
	trigger.element.AddAttributeBool("disabled")
	return trigger
}

// Element returns the trigger's element.
func (trigger *TriggerComponent) Element() *element.HtmlElement { return trigger.element }
