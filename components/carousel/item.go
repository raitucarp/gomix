package carousel

// ItemComponent is one slide.
type ItemComponent struct {
	element *HtmlElement
}

// Item renders a slide, announced as "slide, 2 of 5".
func Item(children ...IsComponent) *ItemComponent {
	element := Div().Element()
	recipe.Part(element, partItem)
	element.Role("group")
	element.Aria("roledescription", "slide")
	for _, child := range children {
		element.Children(child.Element())
	}
	return &ItemComponent{element: element}
}

// Element returns the slide's element.
func (item *ItemComponent) Element() *HtmlElement { return item.element }
