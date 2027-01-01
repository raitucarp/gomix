package image

import (
	"embed"
	"github.com/raitucarp/gomix/components/internal/behavior"
)

// scripts holds the behaviour that shows the fallback.
//
//go:embed scripts
var scripts embed.FS

func init() {
	behavior.RegisterScripts("image", scripts)
}
