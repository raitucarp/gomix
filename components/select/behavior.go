package selectbox

// selectData is the select's behaviour, defined in scripts/gomixSelect.js
// on top of the gomixListbox engine that the listbox package registers.
const selectData RegisteredData = "gomixSelect"

// The bind objects gomixSelect defines or inherits for the parts.
const (
	nativeBinding       RegisteredBinding = "native"
	triggerBinding      RegisteredBinding = "trigger"
	valueTextBinding    RegisteredBinding = "valueText"
	clearTriggerBinding RegisteredBinding = "clearTrigger"
	contentBinding      RegisteredBinding = "content"
	optionBinding       RegisteredBinding = "option"
)

// engineOptions is the options object gomixSelect takes.
type engineOptions struct {
	Multiple bool `json:"multiple,omitempty"`
	Value    any  `json:"value,omitempty"`
	// Custom always uses the scripted picker.
	Custom bool `json:"custom,omitempty"`
}
