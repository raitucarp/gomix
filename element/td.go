package element

import (
	"golang.org/x/net/html"
	"strconv"
	"strings"
)

type td struct {
	el *HtmlElement
}

func (t *td) Element() *HtmlElement { return t.el }
func (t *td) Render() string        { return t.el.Render() }

func Td(children ...IsElement) *td {
	el := &HtmlElement{
		node: &html.Node{
			Type: html.ElementNode,
			Data: "td",
		},
	}

	el.Children(children...)
	t := &td{el: el}

	return t
}

// ColSpan sets how many columns the cell spans.
func (t *td) ColSpan(columns int) *td {
	t.el.AddAttribute("colspan", strconv.Itoa(columns))
	return t
}

// RowSpan sets how many rows the cell spans.
func (t *td) RowSpan(rows int) *td {
	t.el.AddAttribute("rowspan", strconv.Itoa(rows))
	return t
}

// Headers sets the ids of the header cells that head this cell.
func (t *td) Headers(ids ...string) *td {
	t.el.AddAttribute("headers", strings.Join(ids, " "))
	return t
}
