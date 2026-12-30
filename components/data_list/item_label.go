package data_list

// ItemLabelComponent is the name of what an item's value is.
type ItemLabelComponent struct {
	element *HtmlElement
}

// ItemLabel renders an item's label, a dt.
func ItemLabel(children ...IsComponent) *ItemLabelComponent {
	element := Div().Element()
	element.ChangeTagName("dt")
	recipe.Part(element, partItemLabel)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &ItemLabelComponent{element: element}
}

// Element returns the label's element.
func (label *ItemLabelComponent) Element() *HtmlElement { return label.element }
