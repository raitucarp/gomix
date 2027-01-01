package steps

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// NextTriggerComponent is the button that goes on to the next step.
type NextTriggerComponent struct {
	element *element.HtmlElement
}

// NextTrigger renders the button that goes on a step; past the last step
// it completes the process, and it is disabled once complete.
func NextTrigger(children ...components.IsComponent) *NextTriggerComponent {
	element := element.Button().Element()
	recipe.Part(element, partNextTrigger)
	element.AddAttribute("type", "button")
	nextBinding.Bind(element)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &NextTriggerComponent{element: element}
}

// Element returns the trigger's element.
func (trigger *NextTriggerComponent) Element() *element.HtmlElement { return trigger.element }
