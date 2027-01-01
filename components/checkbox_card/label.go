package checkbox_card

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// LabelComponent is the title of a card.
type LabelComponent struct {
	element *element.HtmlElement
}

// Label renders the card's title.
func Label(children ...components.IsComponent) *LabelComponent {
	element := element.Span().Element()
	recipe.Part(element, partLabel)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &LabelComponent{element: element}
}

// Element returns the label's element.
func (label *LabelComponent) Element() *element.HtmlElement { return label.element }
