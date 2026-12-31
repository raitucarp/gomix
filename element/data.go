package element

import "golang.org/x/net/html"

type data struct {
	el *HtmlElement
}

func (d *data) Value(value string) *data {
	d.el.AddAttribute("value", value)
	return d
}

func (d *data) Component()            {}
func (d *data) isHtml()               {}
func (d *data) Element() *HtmlElement { return d.el }
func (d *data) Render() string        { return d.el.Render() }

func Data(children ...IsElement) *data {
	el := &HtmlElement{
		node: &html.Node{
			Type: html.ElementNode,
			Data: "data",
		},
	}

	el.Children(children...)
	d := &data{el: el}
	return d
}
