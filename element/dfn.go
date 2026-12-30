package element

import "golang.org/x/net/html"

type dfn struct {
	el *HtmlElement
}

func (d *dfn) Component()            {}
func (d *dfn) isHtml()               {}
func (d *dfn) Element() *HtmlElement { return d.el }
func (d *dfn) Render() string        { return d.el.Render() }

func Dfn(children ...IsElement) *dfn {
	el := &HtmlElement{
		node: &html.Node{
			Type: html.ElementNode,
			Data: "dfn",
		},
	}

	el.Children(children...)
	d := &dfn{el: el}
	return d
}
