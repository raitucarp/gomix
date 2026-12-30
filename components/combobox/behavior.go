package combobox

// comboboxData is the combobox's behaviour, defined in
// scripts/gomixCombobox.js on top of the gomixListbox engine.
const comboboxData ScriptData = "gomixCombobox"

// The bind objects gomixCombobox defines or inherits for the parts.
const (
	inputBinding        ScriptBinding = "input"
	triggerBinding      ScriptBinding = "trigger"
	clearTriggerBinding ScriptBinding = "clearTrigger"
	contentBinding      ScriptBinding = "content"
	optionBinding       ScriptBinding = "option"
	emptyBinding        ScriptBinding = "empty"
	createBinding       ScriptBinding = "create"
	createTextBinding   ScriptBinding = "createText"
	hiddenInputsBinding ScriptBinding = "hiddenInputs"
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
