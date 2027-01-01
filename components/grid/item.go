package grid

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/styles"
)

// ItemComponent is a child of a grid placed on given tracks.
type ItemComponent struct {
	element *element.HtmlElement
}

// Item renders a grid child.
func Item(children ...components.IsComponent) *ItemComponent {
	item := &ItemComponent{element: element.Div().Element()}
	recipe.Part(item.element, partItem)
	for _, child := range children {
		item.element.Children(child.Element())
	}
	return item
}

// ColumnSpan makes the item count columns wide.
func (item *ItemComponent) ColumnSpan(count int) *ItemComponent {
	item.element.Style(styles.ColSpan(count))
	return item
}

// ColumnSpanFull makes the item as wide as the grid.
func (item *ItemComponent) ColumnSpanFull() *ItemComponent {
	item.element.Style(styles.ColSpanFull())
	return item
}

// ColumnStart starts the item at a column line, counted from 1.
func (item *ItemComponent) ColumnStart(line int) *ItemComponent {
	item.element.Style(styles.ColStart(line))
	return item
}

// ColumnEnd ends the item at a column line, counted from 1.
func (item *ItemComponent) ColumnEnd(line int) *ItemComponent {
	item.element.Style(styles.ColEnd(line))
	return item
}

// RowSpan makes the item count rows tall.
func (item *ItemComponent) RowSpan(count int) *ItemComponent {
	item.element.Style(styles.RowSpan(count))
	return item
}

// RowSpanFull makes the item as tall as the grid.
func (item *ItemComponent) RowSpanFull() *ItemComponent {
	item.element.Style(styles.RowSpanFull())
	return item
}

// RowStart starts the item at a row line, counted from 1.
func (item *ItemComponent) RowStart(line int) *ItemComponent {
	item.element.Style(styles.RowStart(line))
	return item
}

// RowEnd ends the item at a row line, counted from 1.
func (item *ItemComponent) RowEnd(line int) *ItemComponent {
	item.element.Style(styles.RowEnd(line))
	return item
}

// Element returns the item's element.
func (item *ItemComponent) Element() *element.HtmlElement { return item.element }
