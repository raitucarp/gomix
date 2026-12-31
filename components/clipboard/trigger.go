package clipboard

// TriggerComponent is the button that copies the clipboard's value.
type TriggerComponent struct {
	element *HtmlElement
}

// Trigger renders the button that copies the clipboard's value, showing
// children, or an Indicator when there are none.
func Trigger(children ...IsComponent) *TriggerComponent {
	element := Button().Type(ButtonTypeButton).Element()
	recipe.Part(element, partTrigger)
	element.AriaTranslation("label", Messages.CopyToClipboard())
	if len(children) == 0 {
		children = []IsComponent{Indicator()}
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
func (trigger *TriggerComponent) Element() *HtmlElement { return trigger.element }
