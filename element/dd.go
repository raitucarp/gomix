package element

import "golang.org/x/net/html"

type dd struct {
	el *HtmlElement
}

func (d *dd) Component()            {}
func (d *dd) isHtml()               {}
func (d *dd) Element() *HtmlElement { return d.el }
func (d *dd) Render() string        { return d.el.Render() }

func Dd(children ...IsElement) *dd {
	el := &HtmlElement{
		node: &html.Node{
			Type: html.ElementNode,
			Data: "dd",
		},
	}

	el.Children(children...)
	d := &dd{el: el}
	return d
}
