package kanban

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// CardComponent is a card of a board.
type CardComponent struct {
	element    *element.HtmlElement
	identifier string
	title      string
	// moveForm is the card's form for pages without JavaScript, built
	// once the board knows its columns.
	moveForm *element.HtmlElement
}

// Card renders a card known to the server as identifier, titled title,
// with children below the title. The title names the card when a move is
// announced.
func Card(identifier, title string, children ...components.IsComponent) *CardComponent {
	heading := element.Span(element.Text(title)).Element()
	recipe.Part(heading, partCardTitle)
	card := element.Li(heading).Element()
	recipe.Part(card, partCard)
	for _, child := range children {
		card.Children(child.Element())
	}
	card.AddAttribute("data-card", identifier)
	card.TabIndex(0)
	// draggable takes true or false; an empty value would leave it auto.
	card.AddAttribute("draggable", "true")
	cardBinding.Bind(card)
	return &CardComponent{element: card, identifier: identifier, title: title}
}

// Element returns the card's element.
func (card *CardComponent) Element() *element.HtmlElement { return card.element }

// Component returns the card for utility styles.
func (card *CardComponent) Component() *components.Comp { return &components.Comp{El: card.element} }
