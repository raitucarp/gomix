package command

// The command palette's behaviours, defined in scripts/gomixCommand.js, on
// top of the gomixListbox engine, and scripts/gomixCommandDialog.js.
const (
	commandData ScriptData = "gomixCommand"
	dialogData  ScriptData = "gomixCommandDialog"
)

// The bind objects the behaviours define for the parts.
const (
	rootBinding   ScriptBinding = "root"
	inputBinding  ScriptBinding = "input"
	optionBinding ScriptBinding = "option"
	emptyBinding  ScriptBinding = "empty"
	dialogBinding ScriptBinding = "dialog"
)

// engineOptions is the options object gomixCommand takes.
type engineOptions struct {
	Loop   bool   `json:"loop"`
	Filter Filter `json:"filter,omitempty"`
}

// dialogOptions is the options object gomixCommandDialog takes.
type dialogOptions struct {
	Hotkey string `json:"hotkey,omitempty"`
}
