package state

import "github.com/raitucarp/gomix/element"

// Bindable is a value a form control can hold: a number, a flag or text.
type Bindable interface {
	Value
	// control writes the starting value into a form control.
	control(control *element.HtmlElement)
}

// Binds keeps the component, a form control, and bound in step both ways:
// typing changes the value, and changing the value changes the control.
// Text and numbers go in the control's value, and a flag in a checkbox's
// checked.
func (reactions *Reactions) Binds(bound Bindable) *Reactions {
	bound.control(reactions.element)
	return reactions.feature("bind " + bound.expression() + " to me")
}

func (number *NumberValue) control(control *element.HtmlElement) {
	control.AddAttribute("value", number.display())
}

func (text *TextValue) control(control *element.HtmlElement) {
	control.AddAttribute("value", text.display())
}

func (flag *FlagValue) control(control *element.HtmlElement) {
	if flag.initial {
		control.AddAttributeBool("checked")
	}
}
