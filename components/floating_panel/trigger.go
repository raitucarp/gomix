package floating_panel

// TriggerComponent is the button that opens and closes the panel.
type TriggerComponent struct {
	element *HtmlElement
}

// Trigger renders the button that opens the panel, and closes it when it
// is open.
func Trigger(children ...IsComponent) *TriggerComponent {
	element := Button().Type(ButtonTypeButton).Element()
	recipe.Part(element, partTrigger)
	appendChildren(element, children)
	element.Aria("haspopup", "dialog")
	return &TriggerComponent{element: element}
}

// Element returns the trigger's element.
func (trigger *TriggerComponent) Element() *HtmlElement { return trigger.element }

// Component returns the trigger for utility styles.
func (trigger *TriggerComponent) Component() *Comp { return &Comp{El: trigger.element} }
