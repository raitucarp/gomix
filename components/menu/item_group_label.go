package menu

// ItemGroupLabelComponent is the heading of an item group.
type ItemGroupLabelComponent struct {
	element *HtmlElement
}

// ItemGroupLabel renders the heading of an item group, which names the
// group.
func ItemGroupLabel(children ...IsComponent) *ItemGroupLabelComponent {
	element := Div().Element()
	recipe.Part(element, partItemGroupLabel)
	appendChildren(element, children)
	return &ItemGroupLabelComponent{element: element}
}

// Element returns the label's element.
func (label *ItemGroupLabelComponent) Element() *HtmlElement { return label.element }
