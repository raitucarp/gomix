package file_upload

import "embed"

//go:embed scripts
var scripts embed.FS

func init() { RegisterScripts("file-upload", scripts) }

// fileUploadData is the data object of scripts/gomixFileUpload.js.
const fileUploadData ScriptData = "gomixFileUpload"

// Its bind objects, one per part.
const (
	inputBinding             ScriptBinding = "input"
	dropzoneBinding          ScriptBinding = "dropzone"
	itemGroupBinding         ScriptBinding = "itemGroup"
	itemDeleteTriggerBinding ScriptBinding = "itemDeleteTrigger"
	clearTriggerBinding      ScriptBinding = "clearTrigger"
)

// options is the options object gomixFileUpload takes.
type options struct {
	Accept          []string `json:"accept,omitempty"`
	MaximumFiles    int      `json:"maxFiles"`
	MaximumFileSize int64    `json:"maxFileSize,omitempty"`
	MinimumFileSize int64    `json:"minFileSize,omitempty"`
}
