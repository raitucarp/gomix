package behavior

import (
	"github.com/raitucarp/gomix/addons/alpinejs"
	"github.com/raitucarp/gomix/element"
)

// Presence shows el while open is true, with enter and exit transitions,
// and reflects it in data-state ("open" or "closed") for styling.
// initiallyOpen is the state rendered on the server, so that a closed
// element does not flash before Alpine starts.
func Presence(el *element.HtmlElement, open Expr, initiallyOpen bool) {
	a := alpinejs.Alpine(el).
		Show(string(open)).
		Bind("data-state", stateMagic.call(open))
	a.Transition().Attribute()
	if initiallyOpen {
		el.AddAttribute("data-state", "open")
	} else {
		el.AddAttribute("data-state", "closed")
		a.Cloak()
	}
}
