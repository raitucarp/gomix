package meter

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// ValueTextComponent shows a meter's value as text.
type ValueTextComponent struct {
	element *element.HtmlElement
	custom  bool
}

// ValueText renders the meter's value. Without children it shows how full
// the range is, such as "75%"; with them, what they say, such as
// "75 of 100 GB".
func ValueText(children ...components.IsComponent) *ValueTextComponent {
	element := element.Span().Element()
	recipe.Part(element, partValueText)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &ValueTextComponent{element: element, custom: len(children) > 0}
}

// Element returns the value text's element.
func (valueText *ValueTextComponent) Element() *element.HtmlElement { return valueText.element }
