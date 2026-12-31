package tags_input

import (
	"embed"

	"github.com/raitucarp/gomix/i18n"
)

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

// The messages gomixTagsInput says, with the templates they come from.
var tagsInputMessages = []struct {
	message  ScriptMessage
	template i18n.Template
}{
	{"at-most-tags", Messages.Templates().AtMostTags()},
	{"not-valid", Messages.Templates().NotValid()},
	{"already-added", Messages.Templates().AlreadyAdded()},
	{"remove-item", Messages.Templates().RemoveItem()},
	{"item-added", Messages.Templates().ItemAdded()},
	{"item-removed", Messages.Templates().ItemRemoved()},
}
