package behavior

import (
	"github.com/raitucarp/gomix/addons/alpinejs"
	"github.com/raitucarp/gomix/element"
)

// ComponentData names an Alpine data object that a component defines in
// its own scripts, registered with RegisterScripts, e.g. "gomixToggle".
type ComponentData string

// Attach makes el an instance of the data object, created with options
// rendered as a JavaScript literal: x-data="gomixToggle({...})". Attaching
// again replaces the options.
func (data ComponentData) Attach(el *element.HtmlElement, options any) {
	alpinejs.Alpine(el).Data(dataName(data).with(options))
}

// ComponentBinding names a bind object: a set of directives that a
// component's data object defines, or that its script registers with
// Alpine.bind.
type ComponentBinding string

// Bind applies the bind object to el: x-bind="root".
func (binding ComponentBinding) Bind(el *element.HtmlElement) {
	alpinejs.Alpine(el).BindObject(string(binding))
}
