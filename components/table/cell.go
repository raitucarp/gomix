package table

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
	"strconv"
)

// CellComponent is a cell of data.
type CellComponent struct {
	element *element.HtmlElement
}

// Cell renders a cell of data, a td.
func Cell(children ...components.IsComponent) *CellComponent {
	element := element.Td().Element()
	recipe.Part(element, partCell)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &CellComponent{element: element}
}

// Align lines up the cell's content.
func (cell *CellComponent) Align(align Align) *CellComponent {
	cell.element.AddAttribute("data-align", string(align))
	return cell
}

// Numeric lines the cell up at the end, with digits of equal width, for a
// column of numbers.
func (cell *CellComponent) Numeric() *CellComponent {
	cell.element.AddAttributeBool("data-numeric")
	return cell
}

// Span makes the cell cover count columns.
func (cell *CellComponent) Span(count int) *CellComponent {
	cell.element.AddAttribute("colspan", strconv.Itoa(count))
	return cell
}

// Element returns the cell's element.
func (cell *CellComponent) Element() *element.HtmlElement { return cell.element }
