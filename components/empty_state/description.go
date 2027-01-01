package empty_state

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// DescriptionComponent explains an empty state.
type DescriptionComponent struct {
	element *element.HtmlElement
}

// Description renders why there is nothing and what to do about it.
func Description(children ...components.IsComponent) *DescriptionComponent {
	element := element.P().Element()
	recipe.Part(element, partDescription)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &DescriptionComponent{element: element}
}

// Element returns the description's element.
func (description *DescriptionComponent) Element() *element.HtmlElement { return description.element }
