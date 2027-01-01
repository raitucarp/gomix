package floating_panel

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// ControlComponent holds the buttons at the end of the header.
type ControlComponent struct {
	element *element.HtmlElement
}

// Control renders the group of stage and close triggers at the end of the
// header.
func Control(children ...components.IsComponent) *ControlComponent {
	element := element.Div().Element()
	recipe.Part(element, partControl)
	appendChildren(element, children)
	return &ControlComponent{element: element}
}

// Element returns the control's element.
func (control *ControlComponent) Element() *element.HtmlElement { return control.element }
