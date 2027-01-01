package datepicker

import (
	"embed"
	"github.com/raitucarp/gomix/components/internal/behavior"
)

//go:embed scripts
var scripts embed.FS

func init() {
	behavior.RegisterScripts("date-picker", scripts)
}
