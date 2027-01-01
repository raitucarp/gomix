package avatar

import (
	"embed"
	"github.com/raitucarp/gomix/components/internal/behavior"
)

// scripts holds the pictures' failure handling.
//
//go:embed scripts
var scripts embed.FS

func init() {
	behavior.RegisterScripts("avatar", scripts)
}
