package behavior

import (
	"github.com/raitucarp/gomix/addons/alpinejs"
	"github.com/raitucarp/gomix/element"
)

// ComponentData names an Alpine data object that a component defines in
// its own script and registers with RegisterScripts, such as
// "gomixFormatNumber".
type ComponentData string

// Attach puts the data object on el, created with options: any value
// that marshals to JSON, passed to the object's function as its argument.
func (data ComponentData) Attach(el *element.HtmlElement, options any) {
	alpinejs.Alpine(el).Data(dataName(data).with(options))
}
