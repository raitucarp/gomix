package chat

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// HeaderComponent is the bar at the top of a chat.
type HeaderComponent struct {
	element *element.HtmlElement
}

// Header renders the bar at the top of a chat, holding children such as
// the other person's avatar and name, and actions.
func Header(children ...components.IsComponent) *HeaderComponent {
	part := element.Header().Element()
	recipe.Part(part, partHeader)
	for _, child := range children {
		part.Children(child.Element())
	}
	return &HeaderComponent{element: part}
}

// Element returns the header's element.
func (header *HeaderComponent) Element() *element.HtmlElement { return header.element }
