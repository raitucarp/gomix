package behavior

import (
	"embed"

	"github.com/raitucarp/gomix/element"
)

// checkableScripts guard native checkboxes and radio buttons: see
// checkable/gomixCheckable.js. The script works on attributes alone, so
// any component, and any control placed inside a field, gets it by
// rendering the attributes below.
//
//go:embed checkable
var checkableScripts embed.FS

func init() {
	RegisterScripts("checkable", checkableScripts)
}

// The attributes the checkable script reads.
const (
	CheckableReadOnlyAttribute      = "data-readonly"
	CheckableIndeterminateAttribute = "data-indeterminate"
)

// CheckableReadOnly makes a checkbox or radio input read-only: it keeps
// its state when clicked or toggled with Space, is announced as read-only,
// and is still submitted with its form.
func CheckableReadOnly(input *element.HtmlElement) {
	input.AddAttributeBool(CheckableReadOnlyAttribute)
	input.Aria("readonly", "true")
}

// CheckableIndeterminate shows a checkbox input as mixed, neither checked
// nor unchecked, until the user changes it.
func CheckableIndeterminate(input *element.HtmlElement) {
	input.AddAttributeBool(CheckableIndeterminateAttribute)
}
