package element

import (
	"time"

	"golang.org/x/net/html"
)

type del struct {
	el *HtmlElement
}

// Cite sets the address of a document that explains the deletion.
func (d *del) Cite(url string) *del {
	d.el.AddAttribute("cite", url)
	return d
}

func (d *del) DateTime(datetime time.Time) *del {
	d.el.AddAttribute("datetime", datetime.Format("2006-01-02T15:04:05-07:00Z"))
	return d
}

func (d *del) Component()            {}
func (d *del) isHtml()               {}
func (d *del) Element() *HtmlElement { return d.el }
func (d *del) Render() string        { return d.el.Render() }

func Del(children ...IsElement) *del {
	el := &HtmlElement{
		node: &html.Node{
			Type: html.ElementNode,
			Data: "del",
		},
	}

	el.Children(children...)
	d := &del{el: el}
	return d
}
