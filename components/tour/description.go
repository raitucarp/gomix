package tour

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// DescriptionComponent is a step's explanation.
type DescriptionComponent struct {
	element *element.HtmlElement
}

// Description renders a step's explanation, which describes its dialog.
func Description(children ...components.IsComponent) *DescriptionComponent {
	element := element.Div().Element()
	recipe.Part(element, partDescription)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &DescriptionComponent{element: element}
}

// Element returns the description's element.
func (description *DescriptionComponent) Element() *element.HtmlElement { return description.element }
