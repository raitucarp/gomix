package tag

import (
	"embed"
	"github.com/raitucarp/gomix/components/internal/behavior"
)

// scripts holds the close triggers' behaviour.
//
//go:embed scripts
var scripts embed.FS

func init() {
	behavior.RegisterScripts("tag", scripts)
}
