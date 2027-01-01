package clipboard

import (
	"embed"
	"github.com/raitucarp/gomix/components/internal/behavior"
)

// scripts holds the triggers' behaviour.
//
//go:embed scripts
var scripts embed.FS

func init() {
	behavior.RegisterScripts("clipboard", scripts)
}
