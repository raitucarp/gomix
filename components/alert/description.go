package alert

// DescriptionComponent is the detail under an alert's title.
type DescriptionComponent struct {
	element *HtmlElement
}

// Description renders the detail under an alert's title: text, links or
// actions.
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
