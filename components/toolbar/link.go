package toolbar

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/element"
)

// LinkComponent is a link in a toolbar.
type LinkComponent struct {
	element *element.HtmlElement
}

// Link renders a toolbar link to href around children.
func Link(href string, children ...components.IsComponent) *LinkComponent {
	element := element.A().Element()
	element.AddAttribute("href", href)
	recipe.Part(element, partLink)
	behavior.RovingItem(element)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &LinkComponent{element: element}
}

// Element returns the link's element.
func (link *LinkComponent) Element() *element.HtmlElement { return link.element }
