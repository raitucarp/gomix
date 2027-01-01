package floating_panel

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// TriggerComponent is the button that opens and closes the panel.
type TriggerComponent struct {
	element *element.HtmlElement
}

// Trigger renders the button that opens the panel, and closes it when it
// is open.
func Trigger(children ...components.IsComponent) *TriggerComponent {
	element := element.Button().Type(element.ButtonTypeButton).Element()
	recipe.Part(element, partTrigger)
	appendChildren(element, children)
	element.Aria("haspopup", "dialog")
	return &TriggerComponent{element: element}
}

// Element returns the trigger's element.
func (trigger *TriggerComponent) Element() *element.HtmlElement { return trigger.element }

// Component returns the trigger for utility styles.
func (trigger *TriggerComponent) Component() *components.Comp {
	return &components.Comp{El: trigger.element}
}
