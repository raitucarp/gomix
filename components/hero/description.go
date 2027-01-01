package hero

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// DescriptionComponent is the paragraph under a hero's title.
type DescriptionComponent struct {
	element *element.HtmlElement
}

// Description renders the paragraph under the title: what the product
// does, for whom, in a sentence or two.
func Description(children ...components.IsComponent) *DescriptionComponent {
	return &DescriptionComponent{element: part(element.P().Element(), partDescription, children)}
}

// Element returns the description's element.
func (description *DescriptionComponent) Element() *element.HtmlElement { return description.element }
