package call_to_action

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// TitleComponent is a call to action's heading.
type TitleComponent struct {
	element *element.HtmlElement
}

// Title renders the band's heading, a second-level heading: what the
// visitor gains by acting.
func Title(children ...components.IsComponent) *TitleComponent {
	return &TitleComponent{element: part(element.H2().Element(), partTitle, children)}
}

// Element returns the title's element.
func (title *TitleComponent) Element() *element.HtmlElement { return title.element }
