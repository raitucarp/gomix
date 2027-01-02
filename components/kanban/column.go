package kanban

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// ColumnComponent is a column of a board.
type ColumnComponent struct {
	element    *element.HtmlElement
	heading    *element.HtmlElement
	identifier string
	title      string
	cards      []*CardComponent
}

// Column renders a column known to the server as identifier, titled
// title, holding cards in order. An empty column still takes cards.
func Column(identifier, title string, cards ...*CardComponent) *ColumnComponent {
	heading := element.H3(element.Text(title)).Element()
	recipe.Part(heading, partColumnTitle)
	list := element.Ul().Element()
	recipe.Part(list, partList)
	listBinding.Bind(list)
	for _, card := range cards {
		list.Children(card.element)
	}
	column := element.Section(heading, list).Element()
	recipe.Part(column, partColumn)
	column.AddAttribute("data-column", identifier)
	return &ColumnComponent{element: column, heading: heading, identifier: identifier, title: title, cards: cards}
}

// Element returns the column's element.
func (column *ColumnComponent) Element() *element.HtmlElement { return column.element }

// Component returns the column for utility styles.
func (column *ColumnComponent) Component() *components.Comp {
	return &components.Comp{El: column.element}
}
