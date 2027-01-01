package data_list

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// ItemLabelComponent is the name of what an item's value is.
type ItemLabelComponent struct {
	element *element.HtmlElement
}

// ItemLabel renders an item's label, a dt.
func ItemLabel(children ...components.IsComponent) *ItemLabelComponent {
	element := element.Div().Element()
	element.ChangeTagName("dt")
	recipe.Part(element, partItemLabel)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &ItemLabelComponent{element: element}
}

// Element returns the label's element.
func (label *ItemLabelComponent) Element() *element.HtmlElement { return label.element }
