package card

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// MediaComponent is a card's picture, video or map, shown edge to edge
// above the content, or beside it in a horizontal card.
type MediaComponent struct {
	element *element.HtmlElement
}

// Media renders a card's media, such as an image, which fills it.
func Media(children ...components.IsComponent) *MediaComponent {
	element := element.Div().Element()
	recipe.Part(element, partMedia)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &MediaComponent{element: element}
}

// Element returns the media's element.
func (media *MediaComponent) Element() *element.HtmlElement { return media.element }
