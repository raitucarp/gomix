package floating_panel

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// HeaderComponent is the panel's title bar, which moves the panel.
type HeaderComponent struct {
	element *element.HtmlElement
}

// Header renders the title bar: dragging it moves the panel, and so do
// the arrow keys while it has focus.
func Header(children ...components.IsComponent) *HeaderComponent {
	element := element.Div().Element()
	recipe.Part(element, partHeader)
	element.TabIndex(0)
	appendChildren(element, children)
	return &HeaderComponent{element: element}
}

// Element returns the header's element.
func (header *HeaderComponent) Element() *element.HtmlElement { return header.element }
