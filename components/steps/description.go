package steps

// DescriptionComponent is a line saying what a step is about.
type DescriptionComponent struct {
	element *HtmlElement
}

// Description renders a step's description, under its title.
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
