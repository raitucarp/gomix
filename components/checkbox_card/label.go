package checkbox_card

// LabelComponent is the title of a card.
type LabelComponent struct {
	element *HtmlElement
}

// Label renders the card's title.
func Label(children ...IsComponent) *LabelComponent {
	element := Span().Element()
	recipe.Part(element, partLabel)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &LabelComponent{element: element}
}

// Element returns the label's element.
func (label *LabelComponent) Element() *HtmlElement { return label.element }
