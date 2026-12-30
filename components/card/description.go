package card

// DescriptionComponent is the short text under a card's title.
type DescriptionComponent struct {
	element *HtmlElement
}

// Description renders the short text under a card's title.
func Description(children ...IsComponent) *DescriptionComponent {
	element := P().Element()
	recipe.Part(element, partDescription)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &DescriptionComponent{element: element}
}

// Element returns the description's element.
func (description *DescriptionComponent) Element() *HtmlElement { return description.element }
