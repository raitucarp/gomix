package steps

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// PrevTriggerComponent is the button that goes back a step.
type PrevTriggerComponent struct {
	element *element.HtmlElement
}

// PrevTrigger renders the button that goes back a step; it is disabled on
// the first step.
func PrevTrigger(children ...components.IsComponent) *PrevTriggerComponent {
	element := element.Button().Element()
	recipe.Part(element, partPrevTrigger)
	element.AddAttribute("type", "button")
	previousBinding.Bind(element)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &PrevTriggerComponent{element: element}
}

// Element returns the trigger's element.
func (trigger *PrevTriggerComponent) Element() *element.HtmlElement { return trigger.element }
