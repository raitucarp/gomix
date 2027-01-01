package popover

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// TriggerComponent is the button that opens and closes the popover, and
// that the popover is placed next to.
type TriggerComponent struct {
	element *element.HtmlElement
}

// Trigger renders the button that toggles the popover.
func Trigger(children ...components.IsComponent) *TriggerComponent {
	element := element.Button().Type(element.ButtonTypeButton).Element()
	recipe.Part(element, partTrigger)
	appendChildren(element, children)
	return &TriggerComponent{element: element}
}

// Element returns the trigger's element.
func (trigger *TriggerComponent) Element() *element.HtmlElement { return trigger.element }

// Component returns the trigger for utility styles.
func (trigger *TriggerComponent) Component() *components.Comp {
	return &components.Comp{El: trigger.element}
}

// appendChildren adds the elements of components to element.
func appendChildren(element *element.HtmlElement, components []components.IsComponent) {
	for _, component := range components {
		element.Children(component.Element())
	}
}
