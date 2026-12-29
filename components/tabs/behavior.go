package tabs

import "embed"

//go:embed scripts
var scripts embed.FS

func init() { RegisterScripts("tabs", scripts) }

// tabsData is the data object of scripts/gomixTabs.js, on the root.
const tabsData ComponentData = "gomixTabs"

// The bind objects of gomixTabs.
const (
	triggerBinding ComponentBinding = "trigger"
	contentBinding ComponentBinding = "content"
)

// tabsOptions is the options object gomixTabs takes.
type tabsOptions struct {
	Value  string `json:"value"`
	Manual bool   `json:"manual,omitempty"`
}
