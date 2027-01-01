package toggle

import (
	"embed"
	"github.com/raitucarp/gomix/components/internal/behavior"
)

//go:embed scripts
var scripts embed.FS

func init() {
	behavior.RegisterScripts("toggle", scripts)
}

// The toggle's behaviour, defined in scripts/gomixToggle.js.
const (
	toggleData    behavior.ScriptData    = "gomixToggle"
	toggleBinding behavior.ScriptBinding = "root"
)

// toggleOptions is the options object gomixToggle takes.
type toggleOptions struct {
	Pressed bool `json:"pressed"`
}
