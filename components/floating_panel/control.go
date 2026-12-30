package floating_panel

// ControlComponent holds the buttons at the end of the header.
type ControlComponent struct {
	element *HtmlElement
}

// Control renders the group of stage and close triggers at the end of the
// header.
func Control(children ...IsComponent) *ControlComponent {
	element := Div().Element()
	recipe.Part(element, partControl)
	appendChildren(element, children)
	return &ControlComponent{element: element}
}

// Element returns the control's element.
func (control *ControlComponent) Element() *HtmlElement { return control.element }
