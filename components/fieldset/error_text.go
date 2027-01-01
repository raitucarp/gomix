package fieldset

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// ErrorTextComponent says what is wrong with the group.
type ErrorTextComponent struct {
	element *element.HtmlElement
}

// ErrorText renders a message shown, and read out with the group, only
// while the fieldset is invalid.
func ErrorText(children ...components.IsComponent) *ErrorTextComponent {
	element := element.Div().Element()
	recipe.Part(element, partErrorText)
	for _, child := range children {
		element.Children(child.Element())
	}
	element.AddAttributeBool("hidden")
	return &ErrorTextComponent{element: element}
}

// Element returns the error text's element.
func (errorText *ErrorTextComponent) Element() *element.HtmlElement { return errorText.element }
