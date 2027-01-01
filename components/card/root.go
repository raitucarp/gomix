package card

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// RootComponent is a card.
type RootComponent struct {
	element *element.HtmlElement
}

// Root renders a card. Media parts come first; the other parts (Header,
// Body, Footer) are stacked in a content part beside or below the media.
func Root(children ...components.IsComponent) *RootComponent {
	card := &RootComponent{element: element.Div().Element()}
	recipe.Part(card.element, ui.RootPart)

	content := element.Div().Element()
	recipe.Part(content, partContent)
	for _, child := range children {
		if media, isMedia := child.(*MediaComponent); isMedia {
			card.element.Children(media.element)
			continue
		}
		content.Children(child.Element())
	}
	card.element.Children(content)
	return card
}

// Variant sets the card's look.
func (card *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(card.element, ui.KeyVariant, string(variant))
	return card
}

// Size sets the space around the card's content.
func (card *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(card.element, ui.KeySize, string(size))
	return card
}

// Orientation lays the card out vertically, the default, or horizontally,
// with the media beside the content.
func (card *RootComponent) Orientation(orientation behavior.Orientation) *RootComponent {
	recipe.Set(card.element, ui.KeyOrientation, string(orientation))
	return card
}

// Element returns the card's element.
func (card *RootComponent) Element() *element.HtmlElement { return card.element }

// Component returns the card for utility styles.
func (card *RootComponent) Component() *components.Comp { return &components.Comp{El: card.element} }
