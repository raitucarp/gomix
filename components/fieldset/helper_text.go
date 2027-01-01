package fieldset

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// HelperTextComponent is a hint about the whole group.
type HelperTextComponent struct {
	element *element.HtmlElement
}

// HelperText renders a hint about the group, read out with it.
func HelperText(children ...components.IsComponent) *HelperTextComponent {
	element := element.Div().Element()
	recipe.Part(element, partHelperText)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &HelperTextComponent{element: element}
}

// Element returns the helper text's element.
func (helper *HelperTextComponent) Element() *element.HtmlElement { return helper.element }
