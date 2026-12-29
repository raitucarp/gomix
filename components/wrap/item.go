package wrap

// ItemComponent is a child of a wrap that lays out its own children in a
// row aligned to the top.
type ItemComponent struct {
	element *HtmlElement
}

// Item renders a wrap child around children.
func Item(children ...IsComponent) *ItemComponent {
	item := &ItemComponent{element: Div().Element()}
	recipe.Part(item.element, partItem)
	for _, child := range children {
		item.element.Children(child.Element())
	}
	return item
}

// Element returns the item's element.
func (item *ItemComponent) Element() *HtmlElement { return item.element }
