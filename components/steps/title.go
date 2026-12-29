package steps

// TitleComponent is a step's name.
type TitleComponent struct {
	element *HtmlElement
}

// Title renders a step's name.
func Title(children ...IsComponent) *TitleComponent {
	element := Span().Element()
	recipe.Part(element, partTitle)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &TitleComponent{element: element}
}

// Element returns the title's element.
func (title *TitleComponent) Element() *HtmlElement { return title.element }
