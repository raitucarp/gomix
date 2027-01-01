package empty_state

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// RootComponent is an empty state.
type RootComponent struct {
	element *element.HtmlElement
}

// Root renders an empty state of parts: an Indicator, a Title, a
// Description and Actions, or any other content.
func Root(parts ...components.IsComponent) *RootComponent {
	theElement := element.Div().Element()
	recipe.Part(theElement, ui.RootPart)
	content := element.Div().Element()
	recipe.Part(content, partContent)
	for _, part := range parts {
		content.Children(part.Element())
	}
	theElement.Children(content)
	return &RootComponent{element: theElement}
}

// Size sets the empty state's size.
func (empty *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(empty.element, ui.KeySize, string(size))
	return empty
}

// Element returns the empty state's element.
func (empty *RootComponent) Element() *element.HtmlElement { return empty.element }

// Component returns the empty state for utility styles.
func (empty *RootComponent) Component() *components.Comp { return &components.Comp{El: empty.element} }
