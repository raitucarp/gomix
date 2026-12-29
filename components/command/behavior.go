package command

// The command palette's behaviours, defined in scripts/gomixCommand.js, on
// top of the gomixListbox engine, and scripts/gomixCommandDialog.js.
const (
	commandData RegisteredData = "gomixCommand"
	dialogData  RegisteredData = "gomixCommandDialog"
)

// The bind objects the behaviours define for the parts.
const (
	rootBinding   RegisteredBinding = "root"
	inputBinding  RegisteredBinding = "input"
	optionBinding RegisteredBinding = "option"
	emptyBinding  RegisteredBinding = "empty"
	dialogBinding RegisteredBinding = "dialog"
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
