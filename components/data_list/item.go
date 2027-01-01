package data_list

import "github.com/raitucarp/gomix/element"

// ItemComponent is one label and its values.
type ItemComponent struct {
	element *element.HtmlElement
}

// Item renders a label and the values it describes, usually one.
func Item(label *ItemLabelComponent, values ...*ItemValueComponent) *ItemComponent {
	element := element.Div(label.element).Element()
	recipe.Part(element, partItem)
	for _, value := range values {
		element.Children(value.element)
	}
	return &ItemComponent{element: element}
}

// Element returns the item's element.
func (item *ItemComponent) Element() *element.HtmlElement { return item.element }
