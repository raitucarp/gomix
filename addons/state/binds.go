package state

import (
	"github.com/raitucarp/gomix/addons/hyperscript"
	"github.com/raitucarp/gomix/element"
)

// Bindable is a value a form control can hold: a number, a flag or text.
type Bindable interface {
	Value
	control(control *element.HtmlElement)
}

// Binds keeps the component, a form control, and bound in step both ways:
// typing changes the value, and changing the value changes the control.
// The server writes the control with the value's starting value, and the
// control takes the value the page starts with, such as one saved in the
// browser.
func (reactions *Reactions) Binds(bound Bindable) *Reactions {
	bound.control(reactions.Element())
	reactions.script.Features(hyperscript.BindControl(hyperscript.Me(), bound))
	return reactions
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
