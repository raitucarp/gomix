package behavior

import (
	"github.com/raitucarp/gomix/addons/alpinejs"
	"github.com/raitucarp/gomix/element"
)

// RegisteredData names an Alpine data object that a component defines in
// its own scripts folder and adds to the bundle with RegisterScripts, such
// as "gomixListbox". The component's tests check that the script defines
// and registers it.
type RegisteredData string

// Attach gives target the data object, created with options rendered as a
// JavaScript literal. target takes the behaviour's x-data, so the parts
// inside it share the object's state.
func (data RegisteredData) Attach(target *element.HtmlElement, options any) {
	alpinejs.Alpine(target).Data(dataName(data).with(options))
}

// Name returns the data object's name.
func (data RegisteredData) Name() string { return string(data) }

// RegisteredBinding names a bind object of a registered data object: a set
// of directives the object defines for one part, such as "option".
type RegisteredBinding string

// Apply puts the bind object's directives on target, as x-bind="name".
// target must be inside the element the data object is attached to.
func (binding RegisteredBinding) Apply(target *element.HtmlElement) {
	alpinejs.Alpine(target).BindObject(string(binding))
}

// Name returns the bind object's name.
func (binding RegisteredBinding) Name() string { return string(binding) }
