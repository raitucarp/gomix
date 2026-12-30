package stretched_link

// BoxComponent is the area a stretched link makes clickable, such as a card.
type BoxComponent struct {
	element *HtmlElement
}

// Box renders the clickable area holding children, one of which contains
// the stretched link.
func Box(children ...IsComponent) *BoxComponent {
	element := Div().Element()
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
func (box *BoxComponent) Element() *HtmlElement { return box.element }

// Component returns the box for utility styles.
func (box *BoxComponent) Component() *Comp { return &Comp{El: box.element} }
