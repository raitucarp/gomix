package navigationmenu

// LinkComponent is a link of the menu, at the top level or in a panel.
type LinkComponent struct {
	element *HtmlElement
}

// Link renders a link to address. Its children may be a title and a line
// of description.
func Link(address string, children ...IsComponent) *LinkComponent {
	element := A().Href(address).Element()
	recipe.Part(element, partLink)
	RovingItem(element)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &LinkComponent{element: element}
}

// Current marks the link as the page the reader is on.
func (link *LinkComponent) Current() *LinkComponent {
	link.element.Aria("current", "page")
	return link
}

// Element returns the link's element.
func (link *LinkComponent) Element() *HtmlElement { return link.element }
