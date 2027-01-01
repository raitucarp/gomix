package popover

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// HeaderComponent holds the title and description at the top of the popover.
type HeaderComponent struct {
	element *element.HtmlElement
}

// Header renders the title and description at the top of the popover.
func Header(children ...components.IsComponent) *HeaderComponent {
	element := element.Div().Element()
	recipe.Part(element, partHeader)
	appendChildren(element, children)
	return &HeaderComponent{element: element}
}

// Element returns the header's element.
func (header *HeaderComponent) Element() *element.HtmlElement { return header.element }

// Component returns the header for utility styles.
func (header *HeaderComponent) Component() *components.Comp {
	return &components.Comp{El: header.element}
}
