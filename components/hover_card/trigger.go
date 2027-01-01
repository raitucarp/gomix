package hover_card

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// TriggerComponent is the link the card previews.
type TriggerComponent struct {
	element *element.HtmlElement
}

// Trigger renders a link to address. Resting the pointer on it, or
// focusing it, shows the card.
func Trigger(address string, children ...components.IsComponent) *TriggerComponent {
	element := element.A().Href(address).Element()
	recipe.Part(element, partTrigger)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &TriggerComponent{element: element}
}

// Element returns the trigger's element.
func (trigger *TriggerComponent) Element() *element.HtmlElement { return trigger.element }

// Component returns the trigger for utility styles.
func (trigger *TriggerComponent) Component() *components.Comp {
	return &components.Comp{El: trigger.element}
}
