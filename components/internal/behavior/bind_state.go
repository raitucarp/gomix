package behavior

import (
	"github.com/raitucarp/gomix/addons/alpinejs"
	"github.com/raitucarp/gomix/element"
)

// BindState reflects open in el's data-state ("open" or "closed") once
// Alpine starts, so parts can be styled by it. Render the initial
// data-state on the server, so the page is right before Alpine starts.
func BindState(el *element.HtmlElement, open Expr) {
	alpinejs.Alpine(el).Bind("data-state", stateMagic.call(open))
}
