package timeline

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// ContentComponent is what an item says about its event.
type ContentComponent struct {
	element *element.HtmlElement
}

// Content renders an item's text, usually a Title and a Description, or
// any other component, such as a card.
func Content(children ...components.IsComponent) *ContentComponent {
	element := element.Div().Element()
	recipe.Part(element, partContent)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &ContentComponent{element: element}
}

// Element returns the content's element.
func (content *ContentComponent) Element() *element.HtmlElement { return content.element }
