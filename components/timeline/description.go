package timeline

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// DescriptionComponent is the detail under an item's title, such as when
// the event happened.
type DescriptionComponent struct {
	element *element.HtmlElement
}

// Description renders the detail under an item's title.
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
