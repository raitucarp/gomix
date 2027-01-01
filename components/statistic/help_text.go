package statistic

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// HelpTextComponent is the context under a statistic's value, such as the
// period it covers or how it changed.
type HelpTextComponent struct {
	element *element.HtmlElement
}

// HelpText renders the context under a statistic's value.
func HelpText(children ...components.IsComponent) *HelpTextComponent {
	element := element.Div().Element()
	element.ChangeTagName("dd")
	recipe.Part(element, partHelpText)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &HelpTextComponent{element: element}
}

// Element returns the help text's element.
func (help *HelpTextComponent) Element() *element.HtmlElement { return help.element }
