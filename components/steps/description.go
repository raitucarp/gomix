package steps

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// DescriptionComponent is a line saying what a step is about.
type DescriptionComponent struct {
	element *element.HtmlElement
}

// Description renders a step's description, under its title.
func Description(children ...components.IsComponent) *DescriptionComponent {
	element := element.Span().Element()
	recipe.Part(element, partDescription)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &DescriptionComponent{element: element}
}

// Element returns the description's element.
func (description *DescriptionComponent) Element() *element.HtmlElement { return description.element }
