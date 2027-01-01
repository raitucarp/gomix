package tags_input

import (
	"embed"

	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/i18n"
)

//go:embed scripts
var scripts embed.FS

func init() { behavior.RegisterScripts("tags-input", scripts) }

// tagsInputData is the data object of scripts/gomixTagsInput.js.
const tagsInputData behavior.ScriptData = "gomixTagsInput"

// Its bind objects, one per part.
const (
	controlBinding       behavior.ScriptBinding = "control"
	inputBinding         behavior.ScriptBinding = "input"
	deleteTriggerBinding behavior.ScriptBinding = "deleteTrigger"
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
	message  behavior.ScriptMessage
	template i18n.Template
}{
	{"at-most-tags", messages.Messages.Templates().AtMostTags()},
	{"not-valid", messages.Messages.Templates().NotValid()},
	{"already-added", messages.Messages.Templates().AlreadyAdded()},
	{"remove-item", messages.Messages.Templates().RemoveItem()},
	{"item-added", messages.Messages.Templates().ItemAdded()},
	{"item-removed", messages.Messages.Templates().ItemRemoved()},
}
