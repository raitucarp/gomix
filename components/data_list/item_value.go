package data_list

// ItemValueComponent is an item's value.
type ItemValueComponent struct {
	element *HtmlElement
}

// ItemValue renders an item's value, a dd, which can hold any content,
// such as a badge or a link.
func ItemValue(children ...IsComponent) *ItemValueComponent {
	element := Div().Element()
	element.ChangeTagName("dd")
	recipe.Part(element, partItemValue)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &ItemValueComponent{element: element}
}

// Element returns the value's element.
func (value *ItemValueComponent) Element() *HtmlElement { return value.element }
