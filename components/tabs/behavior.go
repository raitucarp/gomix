package tabs

import (
	"embed"
	"github.com/raitucarp/gomix/components/internal/behavior"
)

//go:embed scripts
var scripts embed.FS

func init() { behavior.RegisterScripts("tabs", scripts) }

// tabsData is the data object of scripts/gomixTabs.js, on the root.
const tabsData behavior.ScriptData = "gomixTabs"

// The bind objects of gomixTabs.
const (
	triggerBinding behavior.ScriptBinding = "trigger"
	contentBinding behavior.ScriptBinding = "content"
)

// tabsOptions is the options object gomixTabs takes.
type tabsOptions struct {
	Value  string `json:"value"`
	Manual bool   `json:"manual,omitempty"`
}
