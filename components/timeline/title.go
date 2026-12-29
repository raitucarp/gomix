package timeline

// TitleComponent names an item's event.
type TitleComponent struct {
	element *HtmlElement
}

// Title renders the name of an item's event.
func Title(children ...IsComponent) *TitleComponent {
	element := Div().Element()
	recipe.Part(element, partTitle)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &TitleComponent{element: element}
}

// Element returns the title's element.
func (title *TitleComponent) Element() *HtmlElement { return title.element }
