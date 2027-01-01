package element

import (
	"golang.org/x/net/html"
)

type output struct {
	el *HtmlElement
}

// For names the elements whose values the output is computed from.
func (o *output) For(identifiers ...ElementIdentifier) *output {
	o.el.AddAttribute("for", joinIdentifiers(identifiers))
	return o
}

func (o *output) Form(identifier ElementIdentifier) *output {
	o.el.AddAttribute("form", string(identifier))
	return o
}

func (o *output) Name(name string) *output {
	o.el.AddAttribute("name", name)
	return o
}

func (o *output) Element() *HtmlElement { return o.el }
func (o *output) Render() string        { return o.el.Render() }

func Output(children ...IsElement) *output {
	el := &HtmlElement{
		node: &html.Node{
			Type: html.ElementNode,
			Data: "output",
		},
	}

	el.Children(children...)

	o := &output{el: el}

	return o
}
