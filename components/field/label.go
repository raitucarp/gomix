package field

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// LabelComponent names the field's control.
type LabelComponent struct {
	element   *element.HtmlElement
	indicator *element.HtmlElement
}

// Label renders the field's label. It ends with an asterisk that shows
// while the field is required; the asterisk is hidden from assistive
// technology, which announces the control as required instead.
func Label(children ...components.IsComponent) *LabelComponent {
	theElement := element.Div().Element()
	theElement.ChangeTagName("label")
	recipe.Part(theElement, partLabel)
	for _, child := range children {
		theElement.Children(child.Element())
	}
	indicator := element.Span(element.Text("*")).Element()
	recipe.Part(indicator, partRequiredIndicator)
	indicator.Aria("hidden", "true")
	indicator.AddAttributeBool("hidden")
	theElement.Children(indicator)
	return &LabelComponent{element: theElement, indicator: indicator}
}

// Element returns the label's element.
func (label *LabelComponent) Element() *element.HtmlElement { return label.element }
