package clipboard

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// LabelComponent names a clipboard's input.
type LabelComponent struct {
	element *element.HtmlElement
}

// Label renders the name of the clipboard's input. Give it the input's id
// with For.
func Label(children ...components.IsComponent) *LabelComponent {
	element := element.Span().Element()
	element.ChangeTagName("label")
	recipe.Part(element, partLabel)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &LabelComponent{element: element}
}

// For ties the label to the input with the given id.
func (label *LabelComponent) For(id element.ElementIdentifier) *LabelComponent {
	label.element.AddAttribute("for", string(id))
	return label
}

// Element returns the label's element.
func (label *LabelComponent) Element() *element.HtmlElement { return label.element }
