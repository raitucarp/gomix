package card

// FooterComponent is the bottom of a card, usually its actions.
type FooterComponent struct {
	element *HtmlElement
}

// Footer renders the bottom of a card, laying its children out in a row.
func Footer(children ...IsComponent) *FooterComponent {
	element := Div().Element()
	recipe.Part(element, partFooter)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &FooterComponent{element: element}
}

// Element returns the footer's element.
func (footer *FooterComponent) Element() *HtmlElement { return footer.element }
