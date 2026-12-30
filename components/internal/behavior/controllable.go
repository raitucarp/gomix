package behavior

import (
	"github.com/raitucarp/gomix/addons/alpinejs"
	"github.com/raitucarp/gomix/element"
)

// Controllable lets a parent scope bind el's state property with x-model,
// making the component controlled; without x-model it keeps its own state.
func Controllable(el *element.HtmlElement, property string) {
	alpinejs.Alpine(el).Modelable(property)
}
