package input

// StartElementComponent is content drawn inside the input, at its start.
type StartElementComponent struct {
	element *HtmlElement
}

// StartElement renders an icon or short text inside the input, before the
// value; the input's padding makes room for it. Clicks pass through to the
// input unless they land on a button or link.
func StartElement(children ...IsComponent) *StartElementComponent {
	element := Div().Element()
	recipe.Part(element, partStartElement)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &StartElementComponent{element: element}
}

// Element returns the element's element.
func (start *StartElementComponent) Element() *HtmlElement { return start.element }
