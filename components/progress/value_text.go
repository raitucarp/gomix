package progress

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// ValueTextComponent shows a progress bar's value as text.
type ValueTextComponent struct {
	element *element.HtmlElement
	custom  bool
}

// ValueText renders the bar's value. Without children it shows the
// percentage done, such as "42%"; with them, what they say, such as
// "3 of 8 files".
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
