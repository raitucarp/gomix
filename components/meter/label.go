package meter

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// LabelComponent names a meter.
type LabelComponent struct {
	element *element.HtmlElement
}

// Label renders what the meter measures, such as "Storage". It
// names the meter for assistive technology.
func Label(children ...components.IsComponent) *LabelComponent {
	element := element.Span().Element()
	recipe.Part(element, partLabel)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &LabelComponent{element: element}
}

// Element returns the label's element.
func (label *LabelComponent) Element() *element.HtmlElement { return label.element }
