package table

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// RowComponent is a row of cells.
type RowComponent struct {
	element *element.HtmlElement
}

// Row renders a row of ColumnHeaders and Cells.
func Row(cells ...components.IsComponent) *RowComponent {
	element := element.Tr().Element()
	recipe.Part(element, partRow)
	for _, cell := range cells {
		element.Children(cell.Element())
	}
	return &RowComponent{element: element}
}

// Selected tints the row and marks it selected, as in a table of rows
// someone has checked.
func (row *RowComponent) Selected() *RowComponent {
	row.element.AddAttribute("aria-selected", "true")
	return row
}

// Element returns the row's element.
func (row *RowComponent) Element() *element.HtmlElement { return row.element }
