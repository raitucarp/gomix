package empty_state

// TitleComponent is an empty state's heading.
type TitleComponent struct {
	element *HtmlElement
}

// Title renders the empty state's heading, a level-three heading.
func Title(children ...IsComponent) *TitleComponent {
	element := H3().Element()
	recipe.Part(element, partTitle)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &TitleComponent{element: element}
}

// Element returns the title's element.
func (title *TitleComponent) Element() *HtmlElement { return title.element }
