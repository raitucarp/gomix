package toast

import "embed"

//go:embed scripts
var scripts embed.FS

func init() {
	RegisterScripts("toast", scripts)
}

// The toaster's behaviour, defined in scripts/gomixToaster.js.
const (
	toasterData    ComponentData    = "gomixToaster"
	toasterBinding ComponentBinding = "region"
)
