package toast

import (
	"embed"
	"github.com/raitucarp/gomix/components/internal/behavior"
)

//go:embed scripts
var scripts embed.FS

func init() {
	behavior.RegisterScripts("toast", scripts)
}

// The toaster's behaviour, defined in scripts/gomixToaster.js.
const (
	toasterData    behavior.ScriptData    = "gomixToaster"
	toasterBinding behavior.ScriptBinding = "region"
)
