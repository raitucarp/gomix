package field

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// RootComponent is a field: a control with its label and texts.
type RootComponent struct {
	element    *element.HtmlElement
	labels     []*LabelComponent
	helpers    []*HelperTextComponent
	errors     []*ErrorTextComponent
	control    *control
	identifier string
	state      state
}

// state is what a field passes on to its control.
type state struct {
	invalid  bool
	required bool
	disabled bool
	readOnly bool
}

// Root renders a field around its children: a Label, the control, and any
// HelperText and ErrorText, in the order given. The control is the first
// native control or widget-role element among the other children.
func Root(children ...components.IsComponent) *RootComponent {
	field := &RootComponent{element: element.Div().Element()}
	recipe.Part(field.element, ui.RootPart)
	for _, child := range children {
		// Some components build a new element on every call, so ask once.
		element := child.Element()
		field.element.Children(element)
		switch part := child.(type) {
		case *LabelComponent:
			field.labels = append(field.labels, part)
		case *HelperTextComponent:
			field.helpers = append(field.helpers, part)
		case *ErrorTextComponent:
			field.errors = append(field.errors, part)
		default:
			if field.control == nil {
				if node := findControl(element.GetNode()); node != nil {
					field.control = &control{node: node, describedBy: attribute(node, "aria-describedby")}
				}
			}
		}
	}
	field.identifier = defaultIdentifier(field)
	field.wire()
	return field
}

// Id names the field: the control gets the id and the label and texts ids
// derived from it. Without it the control keeps its own id, or gets one
// derived from the field's content.
func (field *RootComponent) Id(identifier element.ElementIdentifier) *RootComponent {
	field.identifier = string(string(string(identifier)))
	field.wire()
	return field
}

// Invalid marks the control as invalid and shows the error text.
func (field *RootComponent) Invalid() *RootComponent {
	field.state.invalid = true
	field.wire()
	return field
}

// Required marks the control as required and shows the label's asterisk.
func (field *RootComponent) Required() *RootComponent {
	field.state.required = true
	field.wire()
	return field
}

// Disabled disables the control and dims the label.
func (field *RootComponent) Disabled() *RootComponent {
	field.state.disabled = true
	field.wire()
	return field
}

// ReadOnly lets the control be focused and submitted but not changed.
func (field *RootComponent) ReadOnly() *RootComponent {
	field.state.readOnly = true
	field.wire()
	return field
}

// Orientation puts the label above the control (vertical, the default) or
// beside it (horizontal).
func (field *RootComponent) Orientation(orientation behavior.Orientation) *RootComponent {
	recipe.Set(field.element, ui.KeyOrientation, string(orientation))
	return field
}

// Element returns the field's element.
func (field *RootComponent) Element() *element.HtmlElement { return field.element }

// Component returns the field for utility styles.
func (field *RootComponent) Component() *components.Comp { return &components.Comp{El: field.element} }
