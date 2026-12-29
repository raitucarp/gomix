package combobox

// comboboxData is the combobox's behaviour, defined in
// scripts/gomixCombobox.js on top of the gomixListbox engine.
const comboboxData RegisteredData = "gomixCombobox"

// The bind objects gomixCombobox defines or inherits for the parts.
const (
	inputBinding        RegisteredBinding = "input"
	triggerBinding      RegisteredBinding = "trigger"
	clearTriggerBinding RegisteredBinding = "clearTrigger"
	contentBinding      RegisteredBinding = "content"
	optionBinding       RegisteredBinding = "option"
	emptyBinding        RegisteredBinding = "empty"
	createBinding       RegisteredBinding = "create"
	createTextBinding   RegisteredBinding = "createText"
	hiddenInputsBinding RegisteredBinding = "hiddenInputs"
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
