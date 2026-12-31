package element

import "golang.org/x/net/html"

type base struct {
	el *HtmlElement
}

func (b *base) Href(url string) *base {
	b.el.AddAttribute("href", url)
	return b
}

func (b *base) Target(target AnchorTarget) *base {
	b.el.AddAttribute("target", string(target))
	return b
}

func (b *base) Component()            {}
func (b *base) isHtml()               {}
func (b *base) InsideHead()           {}
func (b *base) Element() *HtmlElement { return b.el }
func (b *base) Render() string        { return b.el.Render() }

func Base() *base {
	el := &HtmlElement{
		node: &html.Node{
			Type: html.ElementNode,
			Data: "base",
		},
	}

	b := &base{el: el}
	return b
}
