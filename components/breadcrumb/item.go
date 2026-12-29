package breadcrumb

// ItemComponent is one entry of the breadcrumb's list.
type ItemComponent struct {
	element *HtmlElement
}

// Item renders an entry holding any children, such as a menu trigger that
// lists sibling pages.
func Item(children ...IsComponent) *ItemComponent {
	element := Li().Element()
	recipe.Part(element, partItem)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &ItemComponent{element: element}
}

// Element returns the item's element.
func (item *ItemComponent) Element() *HtmlElement { return item.element }
