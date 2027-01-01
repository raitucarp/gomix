package tabs

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/element"
)

// TriggerComponent is a tab: the button that selects its panel.
type TriggerComponent struct {
	value    string
	disabled bool
	element  *element.HtmlElement
}

// Trigger renders a tab. Its value pairs it with the Content of the same
// value.
func Trigger(value string, children ...components.IsComponent) *TriggerComponent {
	element := element.Button().Element()
	recipe.Part(element, partTrigger)
	element.AddAttribute("type", "button")
	element.Role("tab")
	element.AddAttribute("data-value", value)
	behavior.RovingItem(element)
	triggerBinding.Bind(element)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &TriggerComponent{value: value, element: element}
}

// Disabled keeps the tab from being selected or focused.
func (trigger *TriggerComponent) Disabled() *TriggerComponent {
	trigger.disabled = true
	trigger.element.AddAttributeBool("disabled")
	trigger.element.AddAttributeBool("data-disabled")
	return trigger
}

// Element returns the tab's element.
func (trigger *TriggerComponent) Element() *element.HtmlElement { return trigger.element }
