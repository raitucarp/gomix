package testimonial

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// NameComponent is the name of who said the quote.
type NameComponent struct {
	element *element.HtmlElement
}

// Name renders the person's name.
func Name(children ...components.IsComponent) *NameComponent {
	return &NameComponent{element: part(element.Cite().Element(), partName, children)}
}

// Element returns the name's element.
func (name *NameComponent) Element() *element.HtmlElement { return name.element }
