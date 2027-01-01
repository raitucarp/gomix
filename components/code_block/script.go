package code_block

import (
	"embed"
	"github.com/raitucarp/gomix/components/internal/behavior"
)

// scripts holds the copy button's behaviour, bundled by Use.
//
//go:embed scripts
var scripts embed.FS

func init() {
	behavior.RegisterScripts("code-block", scripts)
}
