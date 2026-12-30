package tour

// TitleComponent is a step's heading.
type TitleComponent struct {
	element *HtmlElement
}

// Title renders a step's heading, which names its dialog.
func Title(children ...IsComponent) *TitleComponent {
	element := H2().Element()
	recipe.Part(element, partTitle)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &TitleComponent{element: element}
}

// Element returns the title's element.
func (title *TitleComponent) Element() *HtmlElement { return title.element }
