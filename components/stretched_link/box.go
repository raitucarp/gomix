package stretched_link

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// BoxComponent is the area a stretched link makes clickable, such as a card.
type BoxComponent struct {
	element *element.HtmlElement
}

// Box renders the clickable area holding children, one of which contains
// the stretched link.
func Box(children ...components.IsComponent) *BoxComponent {
	element := element.Div().Element()
	recipe.Part(element, partBox)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &BoxComponent{element: element}
}

// Article renders the box as an article, for a self-contained item such as
// a blog post in a list.
func (box *BoxComponent) Article() *BoxComponent {
	box.element.ChangeTagName("article")
	return box
}

// Element returns the box's element.
func (box *BoxComponent) Element() *element.HtmlElement { return box.element }

// Component returns the box for utility styles.
func (box *BoxComponent) Component() *components.Comp { return &components.Comp{El: box.element} }
