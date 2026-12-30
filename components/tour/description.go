package tour

// DescriptionComponent is a step's explanation.
type DescriptionComponent struct {
	element *HtmlElement
}

// Description renders a step's explanation, which describes its dialog.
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
