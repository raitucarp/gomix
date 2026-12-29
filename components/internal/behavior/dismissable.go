package behavior

import (
	"github.com/raitucarp/gomix/addons/alpinejs"
	"github.com/raitucarp/gomix/element"
)

// Dismissable runs close when the user clicks outside el or presses Escape
// inside it.
func Dismissable(el *element.HtmlElement, close Expr) {
	alpinejs.Alpine(el).
		OnEvent(alpinejs.Click().Outside(), string(close)).
		OnEvent(alpinejs.Keydown().Key(alpinejs.KeyEscape).Prevent().Stop(), string(close))
}
