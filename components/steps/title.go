package steps

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// TitleComponent is a step's name.
type TitleComponent struct {
	element *element.HtmlElement
}

// Title renders a step's name.
func Title(children ...components.IsComponent) *TitleComponent {
	element := element.Span().Element()
	recipe.Part(element, partTitle)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &TitleComponent{element: element}
}

// Element returns the title's element.
func (title *TitleComponent) Element() *element.HtmlElement { return title.element }
