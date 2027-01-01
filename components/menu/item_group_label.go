package menu

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// ItemGroupLabelComponent is the heading of an item group.
type ItemGroupLabelComponent struct {
	element *element.HtmlElement
}

// ItemGroupLabel renders the heading of an item group, which names the
// group.
func ItemGroupLabel(children ...components.IsComponent) *ItemGroupLabelComponent {
	element := element.Div().Element()
	recipe.Part(element, partItemGroupLabel)
	appendChildren(element, children)
	return &ItemGroupLabelComponent{element: element}
}

// Element returns the label's element.
func (label *ItemGroupLabelComponent) Element() *element.HtmlElement { return label.element }
