package segmented_control

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// ItemComponent is one option of a segmented control.
type ItemComponent struct {
	value   string
	element *element.HtmlElement
	input   *element.HtmlElement
}

// Item renders an option: a label holding a visually hidden radio button,
// whose value is value, and the option's text or icon.
func Item(value string, children ...components.IsComponent) *ItemComponent {
	input := element.Input().Type(element.RadioInputType).Value(value).Element()
	recipe.Part(input, partInput)

	text := element.Span().Element()
	recipe.Part(text, partItemText)
	for _, child := range children {
		text.Children(child.Element())
	}

	element := element.Label(input).Element()
	element.Children(text)
	recipe.Part(element, partItem)
	element.AddAttribute("data-value", value)
	return &ItemComponent{value: value, element: element, input: input}
}

// Disabled keeps the option from being chosen.
func (item *ItemComponent) Disabled() *ItemComponent {
	item.input.AddAttributeBool("disabled")
	item.element.AddAttributeBool("data-disabled")
	return item
}

// Element returns the item's element.
func (item *ItemComponent) Element() *element.HtmlElement { return item.element }
