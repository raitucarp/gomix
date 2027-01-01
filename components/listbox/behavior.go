package listbox

import "github.com/raitucarp/gomix/components/internal/behavior"

// listboxData is the option engine every list component builds on,
// defined in scripts/gomixListbox.js.
const listboxData behavior.ScriptData = "gomixListbox"

// The bind objects gomixListbox defines for the parts.
const (
	listBinding         behavior.ScriptBinding = "list"
	optionBinding       behavior.ScriptBinding = "option"
	hiddenInputsBinding behavior.ScriptBinding = "hiddenInputs"
)

// engineOptions is the options object gomixListbox takes.
type engineOptions struct {
	Multiple     bool   `json:"multiple,omitempty"`
	Value        any    `json:"value,omitempty"`
	Orientation  string `json:"orientation,omitempty"`
	Columns      int    `json:"columns,omitempty"`
	Loop         bool   `json:"loop,omitempty"`
	Deselectable bool   `json:"deselectable,omitempty"`
}
