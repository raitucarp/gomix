package virtual_list

import (
	"strconv"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// RowComponent is a row of a virtual list.
type RowComponent struct {
	element *element.HtmlElement
}

// Row renders a row holding children. Every row of a list must fit the
// list's row height.
func Row(children ...components.IsComponent) *RowComponent {
	row := element.Li().Element()
	recipe.Part(row, partRow)
	for _, child := range children {
		row.Children(child.Element())
	}
	return &RowComponent{element: row}
}

// Element returns the row's element.
func (row *RowComponent) Element() *element.HtmlElement { return row.element }

// Component returns the row for utility styles.
func (row *RowComponent) Component() *components.Comp { return &components.Comp{El: row.element} }

// place numbers the row at index among total rows, for assistive
// technology that cannot count rows that are not in the page.
func (row *RowComponent) place(index, total int) {
	if total < 0 {
		total = unknownTotal
	}
	row.element.AddAttribute("aria-posinset", strconv.Itoa(index+1))
	row.element.AddAttribute("aria-setsize", strconv.Itoa(total))
}
