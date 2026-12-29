package alert

// TitleComponent is an alert's headline.
type TitleComponent struct {
	element *HtmlElement
}

// Title renders an alert's headline.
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
