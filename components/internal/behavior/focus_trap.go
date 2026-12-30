package behavior

import (
	"github.com/raitucarp/gomix/addons/alpinejs"
	"github.com/raitucarp/gomix/element"
)

// FocusTrap keeps focus inside el while active is true and makes the rest
// of the page inert. It needs Alpine's focus plugin, which ui.Use installs.
func FocusTrap(el *element.HtmlElement, active Expr) {
	alpinejs.Alpine(el).Trap(string(active)).Inert().Attribute()
}
