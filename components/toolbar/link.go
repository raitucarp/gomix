package toolbar

// LinkComponent is a link in a toolbar.
type LinkComponent struct {
	element *HtmlElement
}

// Link renders a toolbar link to href around children.
func Link(href string, children ...IsComponent) *LinkComponent {
	element := A().Element()
	element.AddAttribute("href", href)
	recipe.Part(element, partLink)
	RovingItem(element)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &LinkComponent{element: element}
}

// Element returns the link's element.
func (link *LinkComponent) Element() *HtmlElement { return link.element }
