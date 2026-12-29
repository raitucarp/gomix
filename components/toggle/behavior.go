package toggle

import "embed"

//go:embed scripts
var scripts embed.FS

func init() {
	RegisterScripts("toggle", scripts)
}

// The toggle's behaviour, defined in scripts/gomixToggle.js.
const (
	toggleData    ComponentData    = "gomixToggle"
	toggleBinding ComponentBinding = "root"
)

// toggleOptions is the options object gomixToggle takes.
type toggleOptions struct {
	Pressed bool `json:"pressed"`
}
