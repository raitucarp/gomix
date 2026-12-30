package selectbox

// selectData is the select's behaviour, defined in scripts/gomixSelect.js
// on top of the gomixListbox engine that the listbox package registers.
const selectData ScriptData = "gomixSelect"

// The bind objects gomixSelect defines or inherits for the parts.
const (
	nativeBinding       ScriptBinding = "native"
	triggerBinding      ScriptBinding = "trigger"
	valueTextBinding    ScriptBinding = "valueText"
	clearTriggerBinding ScriptBinding = "clearTrigger"
	contentBinding      ScriptBinding = "content"
	optionBinding       ScriptBinding = "option"
)

// engineOptions is the options object gomixSelect takes.
type engineOptions struct {
	Multiple bool `json:"multiple,omitempty"`
	Value    any  `json:"value,omitempty"`
	// Custom always uses the scripted picker.
	Custom bool `json:"custom,omitempty"`
}
