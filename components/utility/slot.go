package utility

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
	"golang.org/x/net/html"
)

type slot struct {
	component *components.Comp
}

func Slot() *slot {
	slot := &slot{
		component: &components.Comp{
			El: element.CreateElementByNode(&html.Node{
				Type: html.ElementNode,
				Data: "slot",
			}),
		},
	}

	return slot
}

func (s *slot) Element() *element.HtmlElement {
	return s.component.El
}
