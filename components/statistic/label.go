package statistic

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// LabelComponent names what a statistic measures.
type LabelComponent struct {
	element *element.HtmlElement
}

// Label renders what a statistic measures, the term of its description list.
func Label(children ...components.IsComponent) *LabelComponent {
	element := element.Div().Element()
	element.ChangeTagName("dt")
	recipe.Part(element, partLabel)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &LabelComponent{element: element}
}

// Element returns the label's element.
func (label *LabelComponent) Element() *element.HtmlElement { return label.element }
