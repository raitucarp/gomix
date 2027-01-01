package empty_state

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// TitleComponent is an empty state's heading.
type TitleComponent struct {
	element *element.HtmlElement
}

// Title renders the empty state's heading, a level-three heading.
func Title(children ...components.IsComponent) *TitleComponent {
	element := element.H3().Element()
	recipe.Part(element, partTitle)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &TitleComponent{element: element}
}

// Element returns the title's element.
func (title *TitleComponent) Element() *element.HtmlElement { return title.element }
