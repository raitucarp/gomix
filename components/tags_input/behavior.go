package tags_input

import "embed"

//go:embed scripts
var scripts embed.FS

func init() { RegisterScripts("tags-input", scripts) }

// tagsInputData is the data object of scripts/gomixTagsInput.js.
const tagsInputData ScriptData = "gomixTagsInput"

// Its bind objects, one per part.
const (
	controlBinding       ScriptBinding = "control"
	inputBinding         ScriptBinding = "input"
	deleteTriggerBinding ScriptBinding = "deleteTrigger"
)

// options is the options object gomixTagsInput takes.
type options struct {
	Delimiter       string `json:"delimiter"`
	Maximum         int    `json:"max,omitempty"`
	Pattern         string `json:"pattern,omitempty"`
	AllowDuplicates bool   `json:"allowDuplicates,omitempty"`
}
