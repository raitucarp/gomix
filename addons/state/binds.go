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
// The control starts with the value's starting value.
func (reactions *Reactions) Binds(bound Bindable) *Reactions {
	bound.control(reactions.Element())
	reactions.script.Features(hyperscript.Bind(bound, hyperscript.Me()))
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
