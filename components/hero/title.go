package hero

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// TitleComponent is a hero's heading.
type TitleComponent struct {
	element *element.HtmlElement
}

// Title renders the hero's heading, the page's first-level heading: a
// page has one, and the hero's title is usually it.
func Title(children ...components.IsComponent) *TitleComponent {
	return &TitleComponent{element: part(element.H1().Element(), partTitle, children)}
}

// Element returns the title's element.
func (title *TitleComponent) Element() *element.HtmlElement { return title.element }
