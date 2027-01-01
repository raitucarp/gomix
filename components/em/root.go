package em

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// RootComponent is stressed emphasis within text.
type RootComponent struct {
	element *element.HtmlElement
}

// Root renders an em element holding children.
func Root(children ...components.IsComponent) *RootComponent {
	element := element.Span().Element()
	element.ChangeTagName("em")
	recipe.Part(element, ui.RootPart)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &RootComponent{element: element}
}

// Element returns the em element.
func (emphasis *RootComponent) Element() *element.HtmlElement { return emphasis.element }

// Component returns the emphasis for utility styles.
func (emphasis *RootComponent) Component() *components.Comp {
	return &components.Comp{El: emphasis.element}
}
