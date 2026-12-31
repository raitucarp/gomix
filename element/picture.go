package element

import (
	"golang.org/x/net/html"
)

type picture struct {
	el *HtmlElement
}

func (p *picture) Element() *HtmlElement { return p.el }
func (p *picture) Render() string        { return p.el.Render() }

func Picture(children ...IsElement) *picture {
	el := &HtmlElement{
		node: &html.Node{
			Type: html.ElementNode,
			Data: "picture",
		},
	}

	el.Children(children...)
	p := &picture{el: el}

	return p
}
