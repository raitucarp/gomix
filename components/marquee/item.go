package marquee

// ItemComponent is one item of a marquee.
type ItemComponent struct {
	element *HtmlElement
}

// Item renders one item of a marquee from children, such as a logo and
// its name. Root wraps other components in an Item itself.
func Item(children ...IsComponent) *ItemComponent {
	element := Div().Element()
	recipe.Part(element, partItem)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &ItemComponent{element: element}
}

// Element returns the item's element.
func (item *ItemComponent) Element() *HtmlElement { return item.element }
