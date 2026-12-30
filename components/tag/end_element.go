package tag

// EndElementComponent is what a tag shows after its label, such as a close
// trigger or a count.
type EndElementComponent struct {
	element *HtmlElement
}

// EndElement renders what a tag shows after its label.
func EndElement(children ...IsComponent) *EndElementComponent {
	element := Span().Element()
	recipe.Part(element, partEndElement)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &EndElementComponent{element: element}
}

// Element returns the end element's element.
func (end *EndElementComponent) Element() *HtmlElement { return end.element }
