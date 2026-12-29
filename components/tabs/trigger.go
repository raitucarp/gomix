package tabs

// TriggerComponent is a tab: the button that selects its panel.
type TriggerComponent struct {
	value    string
	disabled bool
	element  *HtmlElement
}

// Trigger renders a tab. Its value pairs it with the Content of the same
// value.
func Trigger(value string, children ...IsComponent) *TriggerComponent {
	element := Button().Element()
	recipe.Part(element, partTrigger)
	element.AddAttribute("type", "button")
	element.Role("tab")
	element.AddAttribute("data-value", value)
	RovingItem(element)
	AttachBinding(element, triggerBinding)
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
func (trigger *TriggerComponent) Element() *HtmlElement { return trigger.element }
