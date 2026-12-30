package element

import (
	"strconv"
	"strings"

	"golang.org/x/net/html"
)

type th struct {
	el *HtmlElement
}

func (t *th) Abbr(abbr string) *th {
	t.el.AddAttribute("abbr", abbr)
	return t
}

func (t *th) ColSpan(col int) *th {
	t.el.AddAttribute("colspan", strconv.Itoa(col))
	return t
}

func (t *th) RowSpan(row int) *th {
	t.el.AddAttribute("rowspan", strconv.Itoa(row))
	return t
}

// Headers sets the ids of the header cells that head this one.
func (t *th) Headers(ids ...string) *th {
	t.el.AddAttribute("headers", strings.Join(ids, " "))
	return t
}

type ThScope string

const (
	ScopeCol    ThScope = "col"
	ScopeRow    ThScope = "row"
	ScopeColGrp ThScope = "colgroup"
	ScopeRowGrp ThScope = "rowgroup"
)

func (t *th) Scope(scope ThScope) *th {
	t.el.AddAttribute("scope", string(scope))
	return t
}

func (t *th) Element() *HtmlElement { return t.el }
func (t *th) Render() string        { return t.el.Render() }

func Th(children ...IsElement) *th {
	el := &HtmlElement{
		node: &html.Node{
			Type: html.ElementNode,
			Data: "th",
		},
	}

	el.Children(children...)
	t := &th{el: el}

	return t
}
