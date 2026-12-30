package segmented_control

// ItemComponent is one option of a segmented control.
type ItemComponent struct {
	value   string
	element *HtmlElement
	input   *HtmlElement
}

// Item renders an option: a label holding a visually hidden radio button,
// whose value is value, and the option's text or icon.
func Item(value string, children ...IsComponent) *ItemComponent {
	input := Input().Type(RadioInputType).Value(value).Element()
	recipe.Part(input, partInput)

	text := Span().Element()
	recipe.Part(text, partItemText)
	for _, child := range children {
		text.Children(child.Element())
	}

	element := Label(input).Element()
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
func (item *ItemComponent) Element() *HtmlElement { return item.element }
