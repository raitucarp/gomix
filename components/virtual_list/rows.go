package virtual_list

import (
	"github.com/raitucarp/gomix/element"
)

// unknownTotal is the set size of a list whose length is not known.
const unknownTotal = -1

// Rows renders the rows of a window, the answer to the script's request:
// each numbered from the window's offset, in a list of total rows, or of
// an unknown number when total is below zero.
func Rows(window Window, total int, rows ...*RowComponent) *element.HtmlElement {
	var children []element.IsElement
	for index, row := range rows {
		row.place(window.Offset+index, total)
		children = append(children, row.element)
	}
	return element.Fragment(children...).Element()
}
