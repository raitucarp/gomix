package floating_panel

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// TitleComponent is the panel's name.
type TitleComponent struct {
	element *element.HtmlElement
}

// Title renders the panel's name, which labels it.
func Title(children ...components.IsComponent) *TitleComponent {
	element := element.H2().Element()
	recipe.Part(element, partTitle)
	appendChildren(element, children)
	return &TitleComponent{element: element}
}

// Element returns the title's element.
func (title *TitleComponent) Element() *element.HtmlElement { return title.element }
