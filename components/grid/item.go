package grid

// ItemComponent is a child of a grid placed on given tracks.
type ItemComponent struct {
	element *HtmlElement
}

// Item renders a grid child.
func Item(children ...IsComponent) *ItemComponent {
	item := &ItemComponent{element: Div().Element()}
	recipe.Part(item.element, partItem)
	for _, child := range children {
		item.element.Children(child.Element())
	}
	return item
}

// ColumnSpan makes the item count columns wide.
func (item *ItemComponent) ColumnSpan(count int) *ItemComponent {
	item.element.Style(ColSpan(count))
	return item
}

// ColumnSpanFull makes the item as wide as the grid.
func (item *ItemComponent) ColumnSpanFull() *ItemComponent {
	item.element.Style(ColSpanFull())
	return item
}

// ColumnStart starts the item at a column line, counted from 1.
func (item *ItemComponent) ColumnStart(line int) *ItemComponent {
	item.element.Style(ColStart(line))
	return item
}

// ColumnEnd ends the item at a column line, counted from 1.
func (item *ItemComponent) ColumnEnd(line int) *ItemComponent {
	item.element.Style(ColEnd(line))
	return item
}

// RowSpan makes the item count rows tall.
func (item *ItemComponent) RowSpan(count int) *ItemComponent {
	item.element.Style(RowSpan(count))
	return item
}

// RowSpanFull makes the item as tall as the grid.
func (item *ItemComponent) RowSpanFull() *ItemComponent {
	item.element.Style(RowSpanFull())
	return item
}

// RowStart starts the item at a row line, counted from 1.
func (item *ItemComponent) RowStart(line int) *ItemComponent {
	item.element.Style(RowStart(line))
	return item
}

// RowEnd ends the item at a row line, counted from 1.
func (item *ItemComponent) RowEnd(line int) *ItemComponent {
	item.element.Style(RowEnd(line))
	return item
}

// Element returns the item's element.
func (item *ItemComponent) Element() *HtmlElement { return item.element }
