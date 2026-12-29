package timeline

// ContentComponent is what an item says about its event.
type ContentComponent struct {
	element *HtmlElement
}

// Content renders an item's text, usually a Title and a Description, or
// any other component, such as a card.
func Content(children ...IsComponent) *ContentComponent {
	element := Div().Element()
	recipe.Part(element, partContent)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &ContentComponent{element: element}
}

// Element returns the content's element.
func (content *ContentComponent) Element() *HtmlElement { return content.element }
