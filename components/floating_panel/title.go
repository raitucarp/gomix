package floating_panel

// TitleComponent is the panel's name.
type TitleComponent struct {
	element *HtmlElement
}

// Title renders the panel's name, which labels it.
func Title(children ...IsComponent) *TitleComponent {
	element := H2().Element()
	recipe.Part(element, partTitle)
	appendChildren(element, children)
	return &TitleComponent{element: element}
}

// Element returns the title's element.
func (title *TitleComponent) Element() *HtmlElement { return title.element }
