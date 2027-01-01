package inline_edit

import (
	"embed"
	"github.com/raitucarp/gomix/components/internal/behavior"
)

//go:embed scripts
var scripts embed.FS

func init() { behavior.RegisterScripts("inline-edit", scripts) }

// inlineEditData is the data object of scripts/gomixInlineEdit.js.
const inlineEditData behavior.ScriptData = "gomixInlineEdit"

// Its bind objects, one per part.
const (
	previewBinding       behavior.ScriptBinding = "preview"
	fieldBinding         behavior.ScriptBinding = "field"
	editTriggerBinding   behavior.ScriptBinding = "editTrigger"
	submitTriggerBinding behavior.ScriptBinding = "submitTrigger"
	cancelTriggerBinding behavior.ScriptBinding = "cancelTrigger"
)

// options is the options object gomixInlineEdit takes.
type options struct {
	Activation  Activation `json:"activation"`
	Submit      Submit     `json:"submit"`
	Placeholder string     `json:"placeholder,omitempty"`
	Editing     bool       `json:"editing,omitempty"`
}
