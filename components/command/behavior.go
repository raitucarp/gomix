package command

import "github.com/raitucarp/gomix/components/internal/behavior"

// The command palette's behaviours, defined in scripts/gomixCommand.js, on
// top of the gomixListbox engine, and scripts/gomixCommandDialog.js.
const (
	commandData behavior.ScriptData = "gomixCommand"
	dialogData  behavior.ScriptData = "gomixCommandDialog"
)

// The bind objects the behaviours define for the parts.
const (
	rootBinding   behavior.ScriptBinding = "root"
	inputBinding  behavior.ScriptBinding = "input"
	optionBinding behavior.ScriptBinding = "option"
	emptyBinding  behavior.ScriptBinding = "empty"
	dialogBinding behavior.ScriptBinding = "dialog"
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
