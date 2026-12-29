package empty_state

// DescriptionComponent explains an empty state.
type DescriptionComponent struct {
	element *HtmlElement
}

// Description renders why there is nothing and what to do about it.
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
