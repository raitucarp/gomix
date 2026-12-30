package inline_edit

import "embed"

//go:embed scripts
var scripts embed.FS

func init() { RegisterScripts("inline-edit", scripts) }

// inlineEditData is the data object of scripts/gomixInlineEdit.js.
const inlineEditData ScriptData = "gomixInlineEdit"

// Its bind objects, one per part.
const (
	previewBinding       ScriptBinding = "preview"
	fieldBinding         ScriptBinding = "field"
	editTriggerBinding   ScriptBinding = "editTrigger"
	submitTriggerBinding ScriptBinding = "submitTrigger"
	cancelTriggerBinding ScriptBinding = "cancelTrigger"
)

// options is the options object gomixInlineEdit takes.
type options struct {
	Activation  Activation `json:"activation"`
	Submit      Submit     `json:"submit"`
	Placeholder string     `json:"placeholder,omitempty"`
	Editing     bool       `json:"editing,omitempty"`
}
