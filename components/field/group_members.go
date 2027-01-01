package field

import (
	"github.com/raitucarp/gomix/components/internal/behavior"
	"golang.org/x/net/html"
)

// wireGroupMembers passes the field's state on to the native inputs inside
// a group control, such as the radios of a radio group, so the browser
// enforces it and not only assistive technology.
func (field *RootComponent) wireGroupMembers() {
	if isNativeControl(field.control.node) {
		return
	}
	for member := range field.control.node.Descendants() {
		if member.Type != html.ElementNode || !isNativeControl(member) {
			continue
		}
		// Required on every checkbox of a group would demand them all, so
		// only radios, of which the browser then demands one, take it.
		if field.state.required && attribute(member, "type") == "radio" {
			setAttribute(member, "required", "")
		}
		if field.state.disabled {
			setAttribute(member, "disabled", "")
		}
		if field.state.readOnly {
			switch {
			case takesReadOnly(member):
				setAttribute(member, "readonly", "")
			case isCheckable(member):
				setAttribute(member, behavior.CheckableReadOnlyAttribute, "")
			}
		}
	}
}
