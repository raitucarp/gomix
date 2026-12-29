package behavior

import (
	"github.com/raitucarp/gomix/addons/alpinejs"
	"github.com/raitucarp/gomix/element"
)

// ComponentData names an Alpine data object that a component defines in
// one of its own scripts (see RegisterScripts), such as "gomixTabs".
type ComponentData string

// ComponentBinding names a bind object of a component's data object, such
// as the "trigger" binding of gomixTabs.
type ComponentBinding string

// Attach puts the data object on target, created with options: any value
// that marshals to JSON, passed to the object's function as its argument.
func (data ComponentData) Attach(target *element.HtmlElement, options any) {
	alpinejs.Alpine(target).Data(dataName(data).with(options))
}

// AttachData makes target the scope of a component's data object, created
// with options rendered as a JavaScript literal.
func AttachData(target *element.HtmlElement, data ComponentData, options any) {
	data.Attach(target, options)
}

// Bind applies the bind object to target: x-bind="trigger".
func (binding ComponentBinding) Bind(target *element.HtmlElement) {
	alpinejs.Alpine(target).BindObject(string(binding))
}

// AttachBinding applies a bind object of the data object around target.
func AttachBinding(target *element.HtmlElement, binding ComponentBinding) {
	binding.Bind(target)
}
