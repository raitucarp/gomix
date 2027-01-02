package live_chart

import (
	"embed"

	"github.com/raitucarp/gomix/components/internal/behavior"
)

// scripts let the reader pause a live chart.
//
//go:embed scripts
var scripts embed.FS

func init() { behavior.RegisterScripts("live_chart", scripts) }
