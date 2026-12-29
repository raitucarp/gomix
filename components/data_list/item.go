package data_list

// ItemComponent is one label and its values.
type ItemComponent struct {
	element *HtmlElement
}

// Item renders a label and the values it describes, usually one.
func Item(label *ItemLabelComponent, values ...*ItemValueComponent) *ItemComponent {
	element := Div(label.element).Element()
	recipe.Part(element, partItem)
	for _, value := range values {
		element.Children(value.element)
	}
	return &ItemComponent{element: element}
}

// Element returns the item's element.
func (item *ItemComponent) Element() *HtmlElement { return item.element }
