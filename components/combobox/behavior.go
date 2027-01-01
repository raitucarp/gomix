package combobox

import "github.com/raitucarp/gomix/components/internal/behavior"

// comboboxData is the combobox's behaviour, defined in
// scripts/gomixCombobox.js on top of the gomixListbox engine.
const comboboxData behavior.ScriptData = "gomixCombobox"

// The bind objects gomixCombobox defines or inherits for the parts.
const (
	inputBinding        behavior.ScriptBinding = "input"
	triggerBinding      behavior.ScriptBinding = "trigger"
	clearTriggerBinding behavior.ScriptBinding = "clearTrigger"
	contentBinding      behavior.ScriptBinding = "content"
	optionBinding       behavior.ScriptBinding = "option"
	emptyBinding        behavior.ScriptBinding = "empty"
	createBinding       behavior.ScriptBinding = "create"
	createTextBinding   behavior.ScriptBinding = "createText"
	hiddenInputsBinding behavior.ScriptBinding = "hiddenInputs"
)

// engineOptions is the options object gomixCombobox takes.
type engineOptions struct {
	Value       string `json:"value,omitempty"`
	Filter      Filter `json:"filter,omitempty"`
	Remote      bool   `json:"remote,omitempty"`
	Creatable   bool   `json:"creatable,omitempty"`
	OpenOnClick bool   `json:"openOnClick,omitempty"`
	Loop        bool   `json:"loop,omitempty"`
}
