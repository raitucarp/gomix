package popover

// DescriptionComponent is a sentence under the title saying what the
// popover is about.
type DescriptionComponent struct {
	element *HtmlElement
}

// Description renders a sentence that describes the popover. The popover is
// described by it.
func Description(children ...IsComponent) *DescriptionComponent {
	element := P().Element()
	recipe.Part(element, partDescription)
	appendChildren(element, children)
	return &DescriptionComponent{element: element}
}

// Element returns the description's element.
func (description *DescriptionComponent) Element() *HtmlElement { return description.element }

// Component returns the description for utility styles.
func (description *DescriptionComponent) Component() *Comp {
	return &Comp{El: description.element}
}
