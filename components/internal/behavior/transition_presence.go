package behavior

import (
	"github.com/raitucarp/gomix/addons/alpinejs"
	"github.com/raitucarp/gomix/element"
)

// TransitionClasses name the classes Alpine puts on an element during its
// enter and leave transitions. Each stage is a class list, such as
// "gomix-presence__enter".
type TransitionClasses struct {
	Enter      string
	EnterStart string
	EnterEnd   string
	Leave      string
	LeaveStart string
	LeaveEnd   string
}

// TransitionPresence is Presence with transitions drawn by classes rather
// than Alpine's default fade and scale: el is shown while open is true,
// moves through the stages of classes as it enters and leaves, and
// reflects its state in data-state ("open" or "closed"). initiallyOpen is
// the state rendered on the server; a closed element is cloaked until
// Alpine starts, so it does not flash.
func TransitionPresence(el *element.HtmlElement, open Expr, initiallyOpen bool, classes TransitionClasses) {
	alpine := alpinejs.Alpine(el).
		Show(string(open)).
		Bind("data-state", stateMagic.call(open))
	if classes.Enter != "" {
		alpine.Transition().Enter(classes.Enter).Attribute()
	}
	if classes.EnterStart != "" {
		alpine.Transition().EnterStart(classes.EnterStart).Attribute()
	}
	if classes.EnterEnd != "" {
		alpine.Transition().EnterEnd(classes.EnterEnd).Attribute()
	}
	if classes.Leave != "" {
		alpine.Transition().Leave(classes.Leave).Attribute()
	}
	if classes.LeaveStart != "" {
		alpine.Transition().LeaveStart(classes.LeaveStart).Attribute()
	}
	if classes.LeaveEnd != "" {
		alpine.Transition().LeaveEnd(classes.LeaveEnd).Attribute()
	}
	if initiallyOpen {
		el.AddAttribute("data-state", "open")
	} else {
		el.AddAttribute("data-state", "closed")
		alpine.Cloak()
	}
}
