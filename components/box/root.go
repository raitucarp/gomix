package box

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/styles"
)

// RootComponent is a box.
type RootComponent struct {
	element *element.HtmlElement
}

// Root renders a box around children.
func Root(children ...components.IsComponent) *RootComponent {
	box := &RootComponent{element: element.Div().Element()}
	recipe.Part(box.element, ui.RootPart)
	for _, child := range children {
		box.element.Children(child.Element())
	}
	return box
}

// As renders the box as another element, such as a section or an aside,
// so the page keeps its meaning.
func (box *RootComponent) As(tag Tag) *RootComponent {
	box.element.ChangeTagName(string(tag))
	return box
}

// Style applies utility styles to the box, as in
// Style(Px(4), Py(3), BgColor(TokenSurfaceTint)).
func (box *RootComponent) Style(props ...styles.ApplyProp) *RootComponent {
	box.element.Style(props...)
	return box
}

// Element returns the box's element.
func (box *RootComponent) Element() *element.HtmlElement { return box.element }

// Component returns the box for utility styles.
func (box *RootComponent) Component() *components.Comp { return &components.Comp{El: box.element} }
