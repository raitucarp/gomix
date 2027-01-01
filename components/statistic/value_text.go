package statistic

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// ValueTextComponent is a statistic's value.
type ValueTextComponent struct {
	element *element.HtmlElement
}

// ValueText renders a statistic's value from children, as written.
func ValueText(children ...components.IsComponent) *ValueTextComponent {
	element := element.Div().Element()
	element.ChangeTagName("dd")
	recipe.Part(element, partValueText)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &ValueTextComponent{element: element}
}

// Element returns the value's element.
func (value *ValueTextComponent) Element() *element.HtmlElement { return value.element }
