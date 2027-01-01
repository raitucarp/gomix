package clipboard

import "github.com/raitucarp/gomix/element"

// ValueTextComponent shows the clipboard's value as text.
type ValueTextComponent struct {
	element *element.HtmlElement
}

// ValueText renders the clipboard's value as text, such as a link or a
// command to copy.
func ValueText() *ValueTextComponent {
	element := element.Span().Element()
	recipe.Part(element, partValueText)
	return &ValueTextComponent{element: element}
}

// Element returns the value text's element.
func (text *ValueTextComponent) Element() *element.HtmlElement { return text.element }
