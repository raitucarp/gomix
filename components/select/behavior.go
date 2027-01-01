package selectbox

import "github.com/raitucarp/gomix/components/internal/behavior"

// selectData is the select's behaviour, defined in scripts/gomixSelect.js
// on top of the gomixListbox engine that the listbox package registers.
const selectData behavior.ScriptData = "gomixSelect"

// The bind objects gomixSelect defines or inherits for the parts.
const (
	nativeBinding       behavior.ScriptBinding = "native"
	triggerBinding      behavior.ScriptBinding = "trigger"
	valueTextBinding    behavior.ScriptBinding = "valueText"
	clearTriggerBinding behavior.ScriptBinding = "clearTrigger"
	contentBinding      behavior.ScriptBinding = "content"
	optionBinding       behavior.ScriptBinding = "option"
)

// engineOptions is the options object gomixSelect takes.
type engineOptions struct {
	Multiple bool `json:"multiple,omitempty"`
	Value    any  `json:"value,omitempty"`
	// Custom always uses the scripted picker.
	Custom bool `json:"custom,omitempty"`
}
