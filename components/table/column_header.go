package table

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
	"strconv"
)

// ColumnHeaderComponent is the heading of a column, or of a row.
type ColumnHeaderComponent struct {
	element *element.HtmlElement
}

// ColumnHeader renders the heading of a column, a th with scope col.
func ColumnHeader(children ...components.IsComponent) *ColumnHeaderComponent {
	element := element.Th().Element()
	recipe.Part(element, partColumnHeader)
	element.AddAttribute("scope", "col")
	for _, child := range children {
		element.Children(child.Element())
	}
	return &ColumnHeaderComponent{element: element}
}

// RowHeader makes the header name its row instead, such as the first cell
// of a body row (scope row).
func (header *ColumnHeaderComponent) RowHeader() *ColumnHeaderComponent {
	header.element.AddAttribute("scope", "row")
	return header
}

// Align lines up the header's content.
func (header *ColumnHeaderComponent) Align(align Align) *ColumnHeaderComponent {
	header.element.AddAttribute("data-align", string(align))
	return header
}

// Numeric lines up the header with a column of numbers, at the end.
func (header *ColumnHeaderComponent) Numeric() *ColumnHeaderComponent {
	header.element.AddAttributeBool("data-numeric")
	return header
}

// Sort says which order the rows are sorted in by this column.
func (header *ColumnHeaderComponent) Sort(sort Sort) *ColumnHeaderComponent {
	header.element.Aria("sort", string(sort))
	return header
}

// Span makes the header cover count columns.
func (header *ColumnHeaderComponent) Span(count int) *ColumnHeaderComponent {
	header.element.AddAttribute("colspan", strconv.Itoa(count))
	return header
}

// Element returns the header's element.
func (header *ColumnHeaderComponent) Element() *element.HtmlElement { return header.element }
