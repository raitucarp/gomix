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
	tag := element.Button().Element()
	recipe.Part(tag, partTrigger)
	tag.AddAttribute("type", "button")
	tag.RoleTab()
	tag.AddAttribute("data-value", value)
	behavior.RovingItem(tag)
	triggerBinding.Bind(tag)
	for _, child := range children {
		tag.Children(child.Element())
	}
	return &TriggerComponent{value: value, element: tag}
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
