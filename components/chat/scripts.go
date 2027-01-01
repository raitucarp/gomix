package chat

import (
	"embed"
	"github.com/raitucarp/gomix/components/internal/behavior"
)

// scripts keep a log scrolled to its newest message, and let a composer
// send on Enter and empty itself once htmx has sent its message.
//
//go:embed scripts
var scripts embed.FS

func init() {
	behavior.RegisterScripts("chat", scripts)
}
