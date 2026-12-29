package listbox

// listboxData is the option engine every list component builds on,
// defined in scripts/gomixListbox.js.
const listboxData ScriptData = "gomixListbox"

// The bind objects gomixListbox defines for the parts.
const (
	listBinding         ScriptBinding = "list"
	optionBinding       ScriptBinding = "option"
	hiddenInputsBinding ScriptBinding = "hiddenInputs"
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
