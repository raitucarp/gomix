package progress

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// LabelComponent names a progress bar.
type LabelComponent struct {
	element *element.HtmlElement
}

// Label renders what the bar measures, such as "Uploading photos". It
// names the bar for assistive technology.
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
