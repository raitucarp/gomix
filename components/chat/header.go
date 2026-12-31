package chat

// HeaderComponent is the bar at the top of a chat.
type HeaderComponent struct {
	element *HtmlElement
}

// Header renders the bar at the top of a chat, holding children such as
// the other person's avatar and name, and actions.
func Header(children ...IsComponent) *HeaderComponent {
	element := HtmlHeader().Element()
	recipe.Part(element, partHeader)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &HeaderComponent{element: element}
}

// Element returns the header's element.
func (header *HeaderComponent) Element() *HtmlElement { return header.element }
