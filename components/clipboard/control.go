package clipboard

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// ControlComponent lays out an input and its trigger side by side.
type ControlComponent struct {
	element  *element.HtmlElement
	children []components.IsComponent
}

// Control renders a row holding an Input and a Trigger, or other parts.
func Control(children ...components.IsComponent) *ControlComponent {
	element := element.Div().Element()
	recipe.Part(element, partControl)
	return &ControlComponent{element: element, children: children}
}

// Element returns the control's element, with its children. Root fills in
// the value of the parts that show it before rendering them.
func (control *ControlComponent) Element() *element.HtmlElement {
	for _, child := range control.children {
		control.element.Children(child.Element())
	}
	control.children = nil
	return control.element
}
