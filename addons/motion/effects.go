package motion

import (
	"strconv"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// Effects are the motion effects of one component.
type Effects struct {
	element *element.HtmlElement
}

// Motion gives a component motion effects.
func Motion(component components.IsComponent) *Effects {
	return &Effects{element: component.Element()}
}

// Element returns the component's element.
func (effects *Effects) Element() *element.HtmlElement { return effects.element }

// Component returns the component, to style it.
func (effects *Effects) Component() *components.Comp { return &components.Comp{El: effects.element} }

// set sets an attribute of the element.
func (effects *Effects) set(attribute, value string) *Effects {
	effects.element.AddAttribute(attribute, value)
	return effects
}

// milliseconds writes a duration attribute.
func (effects *Effects) milliseconds(attribute string, milliseconds int) *Effects {
	return effects.set(attribute, strconv.Itoa(milliseconds))
}
