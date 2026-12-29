package editable

import "embed"

//go:embed scripts
var scripts embed.FS

func init() { RegisterScripts("editable", scripts) }

// editableData is the data object of scripts/gomixEditable.js.
const editableData ScriptData = "gomixEditable"

// Its bind objects, one per part.
const (
	previewBinding       ScriptBinding = "preview"
	fieldBinding         ScriptBinding = "field"
	editTriggerBinding   ScriptBinding = "editTrigger"
	submitTriggerBinding ScriptBinding = "submitTrigger"
	cancelTriggerBinding ScriptBinding = "cancelTrigger"
)

// options is the options object gomixEditable takes.
type options struct {
	Activation  Activation `json:"activation"`
	Submit      Submit     `json:"submit"`
	Placeholder string     `json:"placeholder,omitempty"`
	Editing     bool       `json:"editing,omitempty"`
}
