package timeline

// DescriptionComponent is the detail under an item's title, such as when
// the event happened.
type DescriptionComponent struct {
	element *HtmlElement
}

// Description renders the detail under an item's title.
func Description(children ...IsComponent) *DescriptionComponent {
	element := Div().Element()
	recipe.Part(element, partDescription)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &DescriptionComponent{element: element}
}

// Element returns the description's element.
func (description *DescriptionComponent) Element() *HtmlElement { return description.element }
