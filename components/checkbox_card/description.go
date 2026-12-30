package checkbox_card

// DescriptionComponent is a line of detail under a card's title.
type DescriptionComponent struct {
	element *HtmlElement
}

// Description renders detail shown under the card's title.
func Description(children ...IsComponent) *DescriptionComponent {
	element := Span().Element()
	recipe.Part(element, partDescription)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &DescriptionComponent{element: element}
}

// Element returns the description's element.
func (description *DescriptionComponent) Element() *HtmlElement { return description.element }
